






package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/users-service/handler"
	"github.com/example/promo-system/users-service/mocks"
	"github.com/example/promo-system/users-service/model"
	"github.com/example/promo-system/users-service/repository"
	"github.com/example/promo-system/users-service/service"

	"golang.org/x/crypto/bcrypt"
)

type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func newEngineWithMocks(t *testing.T) (*gin.Engine, *mocks.UserRepository, *mocks.Producer) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := &mocks.UserRepository{}
	prod := &mocks.Producer{}
	svc := service.New(repo, prod, service.WithClock(fixedClock{t: time.Unix(1_700_000_000, 0).UTC()}))
	r := gin.New()
	handler.New(svc).Register(r)
	return r, repo, prod
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	buf, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}




func TestUsersREST_Register_PersistsAndPublishes(t *testing.T) {
	r, repo, prod := newEngineWithMocks(t)

	var persisted *model.User
	repo.On("Create", mock.Anything, mock.MatchedBy(func(u *model.User) bool {
		persisted = u
		return u.Email == "alice@example.com" && u.Username == "alice"
	})).Return(nil)

	prod.On("Publish",
		mock.Anything,
		events.TopicUserRegistered,
		mock.AnythingOfType("string"),
		mock.MatchedBy(func(v any) bool {
			e, ok := v.(events.UserRegistered)
			return ok && e.Email == "alice@example.com" && e.Username == "alice"
		}),
	).Return(nil)

	w := doJSON(t, r, http.MethodPost, "/api/v1/users/register", map[string]string{
		"email": "alice@example.com", "username": "alice", "password": "s3cret-pw",
	})

	require.Equal(t, http.StatusCreated, w.Code, "body=%s", w.Body.String())
	var resp struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		Username  string `json:"username"`
		CreatedAt int64  `json:"created_at"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp.ID)
	assert.Equal(t, "alice@example.com", resp.Email)
	assert.Equal(t, int64(1_700_000_000), resp.CreatedAt)

	
	
	require.NotNil(t, persisted)
	assert.Equal(t, resp.ID, persisted.ID)
	
	assert.NotEqual(t, "s3cret-pw", persisted.PasswordHash)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(persisted.PasswordHash), []byte("s3cret-pw")))

	repo.AssertExpectations(t)
	prod.AssertExpectations(t)
}



func TestUsersREST_Register_DuplicateEmail409(t *testing.T) {
	r, repo, prod := newEngineWithMocks(t)

	repo.On("Create", mock.Anything, mock.Anything).Return(repository.ErrDuplicate)

	w := doJSON(t, r, http.MethodPost, "/api/v1/users/register", map[string]string{
		"email": "taken@example.com", "username": "bob", "password": "longenoughpw",
	})

	require.Equal(t, http.StatusConflict, w.Code, "body=%s", w.Body.String())
	prod.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}



func TestUsersREST_GetByID_404WhenMissing(t *testing.T) {
	r, repo, _ := newEngineWithMocks(t)
	repo.On("GetByID", mock.Anything, "missing").Return(nil, repository.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code, "body=%s", w.Body.String())
	repo.AssertExpectations(t)
}



func TestUsersREST_Login_Success(t *testing.T) {
	r, repo, _ := newEngineWithMocks(t)

	
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse"), bcrypt.MinCost)
	repo.On("GetByEmail", mock.Anything, "carol@example.com").Return(&model.User{
		ID: "uid-carol", Email: "carol@example.com", Username: "carol",
		PasswordHash: string(hash),
		CreatedAt:    time.Unix(1_700_000_000, 0).UTC(),
	}, nil)

	w := doJSON(t, r, http.MethodPost, "/api/v1/users/login", map[string]string{
		"email": "carol@example.com", "password": "correct-horse",
	})
	require.Equal(t, http.StatusOK, w.Code, "body=%s", w.Body.String())

	var resp struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "uid-carol", resp.ID)
}


var _ = context.Background
