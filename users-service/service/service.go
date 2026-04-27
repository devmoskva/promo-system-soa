







package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/pkg/kafkax"
	"github.com/example/promo-system/users-service/model"
	"github.com/example/promo-system/users-service/repository"
)



var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidUsername = errors.New("invalid username")
	ErrWeakPassword    = errors.New("password too short")
	ErrEmailTaken      = errors.New("email already registered")
	ErrUserNotFound    = errors.New("user not found")
)



type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }



type Service struct {
	repo     repository.UserRepository
	producer kafkax.Producer
	clock    Clock
}

type Option func(*Service)


func WithClock(c Clock) Option { return func(s *Service) { s.clock = c } }

func New(repo repository.UserRepository, producer kafkax.Producer, opts ...Option) *Service {
	s := &Service{repo: repo, producer: producer, clock: realClock{}}
	for _, o := range opts {
		o(s)
	}
	return s
}


type RegisterInput struct {
	Email    string
	Username string
	Password string
}





func (s *Service) Register(ctx context.Context, in RegisterInput) (*model.User, error) {
	if !isValidEmail(in.Email) {
		return nil, ErrInvalidEmail
	}
	if !isValidUsername(in.Username) {
		return nil, ErrInvalidUsername
	}
	if len(in.Password) < 8 {
		return nil, ErrWeakPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &model.User{
		ID:           uuid.NewString(),
		Email:        in.Email,
		Username:     in.Username,
		PasswordHash: string(hash),
		CreatedAt:    s.clock.Now(),
	}

	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	
	
	evt := events.UserRegistered{
		UserID:       u.ID,
		Email:        u.Email,
		Username:     u.Username,
		RegisteredAt: u.CreatedAt.Unix(),
	}
	if err := s.producer.Publish(ctx, events.TopicUserRegistered, u.ID, evt); err != nil {
		return u, fmt.Errorf("publish user.registered: %w", err)
	}
	return u, nil
}


func (s *Service) GetByID(ctx context.Context, id string) (*model.User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	return u, err
}




func (s *Service) Login(ctx context.Context, email, password string) (*model.User, error) {
	if !isValidEmail(email) {
		return nil, ErrInvalidEmail
	}
	u, err := s.repo.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, ErrUserNotFound 
	}
	return u, nil
}



var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func isValidEmail(s string) bool    { return emailRe.MatchString(s) }
func isValidUsername(s string) bool { return usernameRe.MatchString(s) }
