package user

import (
	"context"
	"errors"
	"time"

	"github.com/Emilcha21/2watch/internal/auth"
	"github.com/Emilcha21/2watch/internal/pkg/pgutil"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken         = errors.New("email already taken")
	ErrUsernameTaken      = errors.New("username already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrNotFound           = errors.New("user not found")
)

type Service struct {
	repo   *Repository
	jwtCfg auth.Config
}

func NewService(repo *Repository, jwtCfg auth.Config) *Service {
	return &Service{repo: repo, jwtCfg: jwtCfg}
}

func (s *Service) Register(ctx context.Context, username, email, password string) (AuthResult, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}

	u, err := s.repo.Create(ctx, username, email, string(hash))
	if err != nil {
		if pgutil.IsUniqueViolation(err) {
			switch pgutil.UniqueField(err) {
			case "username":
				return AuthResult{}, ErrUsernameTaken
			default:
				return AuthResult{}, ErrEmailTaken
			}
		}
		return AuthResult{}, err
	}

	token, err := auth.IssueToken(s.jwtCfg, u.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{Token: token, User: toResponse(u)}, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	token, err := auth.IssueToken(s.jwtCfg, u.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{Token: token, User: toResponse(u)}, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (UserResponse, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	return toResponse(u), nil
}

func JWTConfig(secret, issuer string, ttlHours int) auth.Config {
	return auth.Config{
		Secret: secret,
		Issuer: issuer,
		TTL:    time.Duration(ttlHours) * time.Hour,
	}
}
