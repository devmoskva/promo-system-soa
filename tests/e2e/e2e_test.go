













package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/pkg/testutil/fakekafka"
	"github.com/example/promo-system/pkg/testutil/pgtest"

	postshandler "github.com/example/promo-system/posts-service/handler"
	postsrepo "github.com/example/promo-system/posts-service/repository"
	postssvc "github.com/example/promo-system/posts-service/service"
	postspb "github.com/example/promo-system/proto/posts"
	statspb "github.com/example/promo-system/proto/stats"

	statshandler "github.com/example/promo-system/stats-service/handler"
	statskafka "github.com/example/promo-system/stats-service/kafka"
	statsrepo "github.com/example/promo-system/stats-service/repository"
	statssvc "github.com/example/promo-system/stats-service/service"

	usershandler "github.com/example/promo-system/users-service/handler"
	usersrepo "github.com/example/promo-system/users-service/repository"
	userssvc "github.com/example/promo-system/users-service/service"
)



type system struct {
	usersHTTP *httptest.Server
	postsConn *grpc.ClientConn
	postsC    postspb.PostsServiceClient
	statsConn *grpc.ClientConn
	statsC    statspb.StatsServiceClient

	shutdowns []func()
	mu        sync.Mutex
}

func (s *system) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.shutdowns) - 1; i >= 0; i-- {
		s.shutdowns[i]()
	}
}



func startSystem(t *testing.T) *system {
	t.Helper()

	usersPool, usersCleanup := pgtest.NewDatabase(t, pgtest.MigrationsDir("users"))
	postsPool, postsCleanup := pgtest.NewDatabase(t, pgtest.MigrationsDir("posts"))
	statsPool, statsCleanup := pgtest.NewDatabase(t, pgtest.MigrationsDir("stats"))

	broker := fakekafka.NewBroker()
	producer := fakekafka.NewProducer(broker)

	
	gin.SetMode(gin.TestMode)
	usersEngine := gin.New()
	usersService := userssvc.New(usersrepo.NewPostgres(usersPool), producer)
	usershandler.New(usersService).Register(usersEngine)
	usersServer := httptest.NewServer(usersEngine)

	
	postsService := postssvc.New(postsrepo.NewPostgres(postsPool), producer)
	postsGRPC := grpc.NewServer()
	postspb.RegisterPostsServiceServer(postsGRPC, postshandler.New(postsService))
	postsLis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go postsGRPC.Serve(postsLis)

	postsConn, err := grpc.Dial(postsLis.Addr().String(), grpc.WithInsecure(), grpc.WithBlock(), grpc.WithTimeout(3*time.Second))
	require.NoError(t, err)

	
	statsService := statssvc.New(statsrepo.NewPostgres(statsPool))
	statsGRPC := grpc.NewServer()
	statspb.RegisterStatsServiceServer(statsGRPC, statshandler.New(statsService))
	statsLis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go statsGRPC.Serve(statsLis)

	statsConn, err := grpc.Dial(statsLis.Addr().String(), grpc.WithInsecure(), grpc.WithBlock(), grpc.WithTimeout(3*time.Second))
	require.NoError(t, err)

	
	consumerCtx, cancelConsumers := context.WithCancel(context.Background())

	userConsumer := fakekafka.NewConsumer(broker, events.TopicUserRegistered)
	go userConsumer.Run(consumerCtx, statskafka.HandleUserRegistered(statsService))

	promoConsumer := fakekafka.NewConsumer(broker, events.TopicPromoCreated)
	go promoConsumer.Run(consumerCtx, statskafka.HandlePromoCreated(statsService))

	sys := &system{
		usersHTTP: usersServer,
		postsConn: postsConn,
		postsC:    postspb.NewPostsServiceClient(postsConn),
		statsConn: statsConn,
		statsC:    statspb.NewStatsServiceClient(statsConn),
	}
	sys.shutdowns = []func(){
		func() { usersServer.Close() },
		func() { postsConn.Close(); postsGRPC.GracefulStop(); postsLis.Close() },
		func() { statsConn.Close(); statsGRPC.GracefulStop(); statsLis.Close() },
		func() { cancelConsumers() },
		func() { usersCleanup() },
		func() { postsCleanup() },
		func() { statsCleanup() },
	}
	return sys
}



func (s *system) registerUser(t *testing.T, email, username, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"email": email, "username": username, "password": password,
	})
	resp, err := http.Post(s.usersHTTP.URL+"/api/v1/users/register",
		"application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var out struct{ ID string `json:"id"` }
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	require.NotEmpty(t, out.ID)
	return out.ID
}




func TestE2E_RegisterCreatePromoGetStats(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	sys := startSystem(t)
	defer sys.Close()

	email := fmt.Sprintf("alice-%s@example.com", uuid.NewString()[:8])
	userID := sys.registerUser(t, email, "alice"+uuid.NewString()[:6], "p4ssw0rd!")

	
	require.Eventually(t, func() bool {
		resp, err := sys.statsC.GetUserStats(context.Background(), &statspb.GetUserStatsRequest{UserId: userID})
		return err == nil && resp != nil && resp.UserId == userID && resp.PromoCount == 0
	}, 3*time.Second, 25*time.Millisecond, "user_stats row not created")

	
	codeA := "CODE-" + strings.ToUpper(uuid.NewString()[:8])
	codeB := "CODE-" + strings.ToUpper(uuid.NewString()[:8])

	p1, err := sys.postsC.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
		OwnerId: userID, Code: codeA, Description: "first", DiscountPercent: 10,
	})
	require.NoError(t, err)
	p2, err := sys.postsC.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
		OwnerId: userID, Code: codeB, Description: "second", DiscountPercent: 25,
	})
	require.NoError(t, err)

	
	require.Eventually(t, func() bool {
		r, err := sys.statsC.GetUserStats(context.Background(), &statspb.GetUserStatsRequest{UserId: userID})
		return err == nil && r.PromoCount == 2
	}, 3*time.Second, 25*time.Millisecond, "promo_count never reached 2")

	
	for _, pid := range []string{p1.Promo.Id, p2.Promo.Id} {
		resp, err := sys.statsC.GetPromoStats(context.Background(), &statspb.GetPromoStatsRequest{PromoId: pid})
		require.NoError(t, err, "missing promo_stats for %s", pid)
		assert.Equal(t, pid, resp.PromoId)
	}
}





func TestE2E_PostsListMatchesWhatWasCreated(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	sys := startSystem(t)
	defer sys.Close()

	uid := sys.registerUser(t,
		fmt.Sprintf("bob-%s@example.com", uuid.NewString()[:8]),
		"bob"+uuid.NewString()[:6],
		"p4ssw0rd!")

	codes := []string{
		"CODE-" + strings.ToUpper(uuid.NewString()[:6]),
		"CODE-" + strings.ToUpper(uuid.NewString()[:6]),
		"CODE-" + strings.ToUpper(uuid.NewString()[:6]),
	}
	for _, c := range codes {
		_, err := sys.postsC.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
			OwnerId: uid, Code: c, DiscountPercent: 5,
		})
		require.NoError(t, err)
	}

	list, err := sys.postsC.ListPromos(context.Background(), &postspb.ListPromosRequest{
		OwnerId: uid, Limit: 10,
	})
	require.NoError(t, err)
	require.Len(t, list.Promos, 3)

	got := map[string]bool{}
	for _, p := range list.Promos {
		got[p.Code] = true
		assert.Equal(t, uid, p.OwnerId)
	}
	for _, c := range codes {
		assert.True(t, got[c], "missing code %s in ListPromos result", c)
	}
}




func TestE2E_TopUsersLeaderboard(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	sys := startSystem(t)
	defer sys.Close()

	busyUser := sys.registerUser(t,
		fmt.Sprintf("busy-%s@example.com", uuid.NewString()[:8]),
		"busy"+uuid.NewString()[:6],
		"p4ssw0rd!")
	lazyUser := sys.registerUser(t,
		fmt.Sprintf("lazy-%s@example.com", uuid.NewString()[:8]),
		"lazy"+uuid.NewString()[:6],
		"p4ssw0rd!")

	
	for i := 0; i < 4; i++ {
		_, err := sys.postsC.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
			OwnerId: busyUser,
			Code:    "BUSY-" + strings.ToUpper(uuid.NewString()[:8]),
			DiscountPercent: int32(5 + i),
		})
		require.NoError(t, err)
	}
	_, err := sys.postsC.CreatePromo(context.Background(), &postspb.CreatePromoRequest{
		OwnerId: lazyUser, Code: "LAZY-" + strings.ToUpper(uuid.NewString()[:8]), DiscountPercent: 5,
	})
	require.NoError(t, err)

	
	require.Eventually(t, func() bool {
		top, err := sys.statsC.GetTopUsers(context.Background(), &statspb.GetTopUsersRequest{Limit: 10})
		if err != nil || top == nil || len(top.Users) < 2 {
			return false
		}
		byID := map[string]int32{}
		for _, u := range top.Users {
			byID[u.UserId] = u.PromoCount
		}
		return byID[busyUser] == 4 && byID[lazyUser] == 1
	}, 4*time.Second, 30*time.Millisecond, "leaderboard counts never converged")

	top, err := sys.statsC.GetTopUsers(context.Background(), &statspb.GetTopUsersRequest{Limit: 10})
	require.NoError(t, err)

	
	busyRank, lazyRank := -1, -1
	for i, u := range top.Users {
		if u.UserId == busyUser {
			busyRank = i
		}
		if u.UserId == lazyUser {
			lazyRank = i
		}
	}
	require.NotEqual(t, -1, busyRank, "busy user missing from leaderboard")
	require.NotEqual(t, -1, lazyRank, "lazy user missing from leaderboard")
	assert.Less(t, busyRank, lazyRank, "busy user should appear before lazy user")
}
