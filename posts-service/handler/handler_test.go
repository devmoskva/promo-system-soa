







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

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/posts-service/handler"
	"github.com/example/promo-system/posts-service/mocks"
	"github.com/example/promo-system/posts-service/model"
	"github.com/example/promo-system/posts-service/repository"
	"github.com/example/promo-system/posts-service/service"
	postspb "github.com/example/promo-system/proto/posts"
)



type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func newServerWithMocks(t *testing.T) (*handler.GRPCServer, *mocks.PromoRepository, *mocks.Producer) {
	t.Helper()
	repo := &mocks.PromoRepository{}
	prod := &mocks.Producer{}
	svc := service.New(repo, prod, service.WithClock(fixedClock{t: time.Unix(1_700_000_000, 0).UTC()}))
	return handler.New(svc), repo, prod
}





func TestPostsGRPC_CreatePromo_Success(t *testing.T) {
	srv, repo, prod := newServerWithMocks(t)
	ownerID := uuid.NewString()

	
	
	var savedPromo *model.Promo
	repo.On("Create", mock.Anything, mock.MatchedBy(func(p *model.Promo) bool {
		savedPromo = p
		return p.OwnerID == ownerID && p.Code == "SUMMER20" && p.DiscountPercent == 20
	})).Return(nil)

	prod.On("Publish",
		mock.Anything,
		events.TopicPromoCreated,
		mock.AnythingOfType("string"),
		mock.MatchedBy(func(v any) bool {
			e, ok := v.(events.PromoCreated)
			return ok && e.OwnerID == ownerID && e.Code == "SUMMER20"
		}),
	).Return(nil)

	resp, err := srv.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
		OwnerId:         ownerID,
		Code:            "SUMMER20",
		Description:     "20% off summer collection",
		DiscountPercent: 20,
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.Promo)

	
	
	require.NotNil(t, savedPromo, "repo.Create was not called")
	assert.Equal(t, resp.Promo.Id, savedPromo.ID, "returned ID must match the ID that was saved")
	assert.Equal(t, ownerID, savedPromo.OwnerID)
	assert.Equal(t, "SUMMER20", savedPromo.Code)
	assert.Equal(t, int32(20), savedPromo.DiscountPercent)
	assert.Equal(t, int64(1_700_000_000), savedPromo.CreatedAt.Unix())

	repo.AssertExpectations(t)
	prod.AssertExpectations(t)
}




func TestPostsGRPC_CreatePromo_InvalidDiscountRejected(t *testing.T) {
	srv, repo, prod := newServerWithMocks(t)
	
	

	_, err := srv.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
		OwnerId:         uuid.NewString(),
		Code:            "BADPROMO",
		DiscountPercent: 150, 
	})

	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok, "error must be a gRPC status")
	assert.Equal(t, codes.InvalidArgument, st.Code())

	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	prod.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}



func TestPostsGRPC_ListPromos_ReturnsRepoRows(t *testing.T) {
	srv, repo, prod := newServerWithMocks(t)
	ownerID := uuid.NewString()

	rows := []*model.Promo{
		{ID: uuid.NewString(), OwnerID: ownerID, Code: "A", Description: "desc-a", DiscountPercent: 5, CreatedAt: time.Unix(1_700_000_000, 0).UTC()},
		{ID: uuid.NewString(), OwnerID: ownerID, Code: "B", Description: "desc-b", DiscountPercent: 15, CreatedAt: time.Unix(1_700_000_100, 0).UTC()},
	}
	repo.On("ListByOwner", mock.Anything, ownerID, int32(10), int32(5)).Return(rows, nil)

	resp, err := srv.ListPromos(context.Background(), &postspb.ListPromosRequest{
		OwnerId: ownerID, Limit: 10, Offset: 5,
	})
	require.NoError(t, err)
	require.Len(t, resp.Promos, 2)
	assert.Equal(t, "A", resp.Promos[0].Code)
	assert.Equal(t, "B", resp.Promos[1].Code)
	assert.Equal(t, int32(15), resp.Promos[1].DiscountPercent)

	repo.AssertExpectations(t)
	
	prod.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}





func TestPostsGRPC_GetPromo_NotFound(t *testing.T) {
	srv, repo, _ := newServerWithMocks(t)
	id := uuid.NewString()
	repo.On("GetByID", mock.Anything, id).Return(nil, repository.ErrNotFound)

	_, err := srv.GetPromo(context.Background(), &postspb.GetPromoRequest{Id: id})
	require.Error(t, err)
	st, _ := status.FromError(err)
	assert.Equal(t, codes.NotFound, st.Code())
}
