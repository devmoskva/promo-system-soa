





package handler_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	statspb "github.com/example/promo-system/proto/stats"
	"github.com/example/promo-system/stats-service/handler"
	"github.com/example/promo-system/stats-service/mocks"
	"github.com/example/promo-system/stats-service/model"
	"github.com/example/promo-system/stats-service/repository"
	"github.com/example/promo-system/stats-service/service"
)

func newServerWithMock(t *testing.T) (*handler.GRPCServer, *mocks.StatsRepository) {
	t.Helper()
	repo := &mocks.StatsRepository{}
	return handler.New(service.New(repo)), repo
}


func TestStatsGRPC_GetUserStats_ReturnsRepoRow(t *testing.T) {
	srv, repo := newServerWithMock(t)
	uid := uuid.NewString()
	registered := time.Unix(1_700_000_000, 0).UTC()

	repo.On("GetUserStat", mock.Anything, uid).Return(&model.UserStat{
		UserID: uid, PromoCount: 7, RegisteredAt: registered,
	}, nil)

	resp, err := srv.GetUserStats(context.Background(), &statspb.GetUserStatsRequest{UserId: uid})
	require.NoError(t, err)
	assert.Equal(t, uid, resp.UserId)
	assert.Equal(t, int32(7), resp.PromoCount)
	assert.Equal(t, int64(1_700_000_000), resp.RegisteredAt)

	repo.AssertExpectations(t)
}



func TestStatsGRPC_GetUserStats_NotFoundMapsToGRPCCode(t *testing.T) {
	srv, repo := newServerWithMock(t)
	uid := uuid.NewString()
	repo.On("GetUserStat", mock.Anything, uid).Return(nil, repository.ErrNotFound)

	_, err := srv.GetUserStats(context.Background(), &statspb.GetUserStatsRequest{UserId: uid})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
	repo.AssertExpectations(t)
}




func TestStatsGRPC_GetTopUsers_PassesLimitAndReturnsOrder(t *testing.T) {
	srv, repo := newServerWithMock(t)

	rows := []*model.UserStat{
		{UserID: "u1", PromoCount: 9},
		{UserID: "u2", PromoCount: 5},
		{UserID: "u3", PromoCount: 1},
	}
	repo.On("TopUsers", mock.Anything, int32(3)).Return(rows, nil)

	resp, err := srv.GetTopUsers(context.Background(), &statspb.GetTopUsersRequest{Limit: 3})
	require.NoError(t, err)
	require.Len(t, resp.Users, 3)
	assert.Equal(t, "u1", resp.Users[0].UserId)
	assert.Equal(t, int32(9), resp.Users[0].PromoCount)
	assert.Equal(t, "u3", resp.Users[2].UserId)

	repo.AssertExpectations(t)
}


func TestStatsGRPC_GetPromoStats_HappyPath(t *testing.T) {
	srv, repo := newServerWithMock(t)
	pid := uuid.NewString()
	repo.On("GetPromoStat", mock.Anything, pid).Return(&model.PromoStat{
		PromoID: pid, OwnerID: uuid.NewString(), Views: 42, Uses: 3,
		CreatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}, nil)

	resp, err := srv.GetPromoStats(context.Background(), &statspb.GetPromoStatsRequest{PromoId: pid})
	require.NoError(t, err)
	assert.Equal(t, pid, resp.PromoId)
	assert.Equal(t, int32(42), resp.Views)
	assert.Equal(t, int32(3), resp.Uses)
	repo.AssertExpectations(t)
}
