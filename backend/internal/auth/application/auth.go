package application

import (
	"context"
	"strings"

	"suzuki-sales/backend/internal/auth/domain"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
)

// UserFinder mencari user.
type UserFinder interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id int64) (*domain.User, error)
}

// Service adalah use case auth.
type Service struct {
	users UserFinder
	jwt   *httpapi.JWTService
}

// New membuat auth Service.
func New(users UserFinder, jwt *httpapi.JWTService) *Service {
	return &Service{users: users, jwt: jwt}
}

// LoginOutput hasil login.
type LoginOutput struct {
	AccessToken  string      `json:"access_token"`
	ExpiresIn    int64       `json:"expires_in"`
	RefreshToken string      `json:"refresh_token"`
	User         PublicUser  `json:"user"`
}

// PublicUser user tanpa hash.
type PublicUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// Login memvalidasi credential dan menerbitkan token.
func (s *Service) Login(ctx context.Context, email, password string) (*LoginOutput, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, errs.ErrInvalidCreds
	}
	if !user.IsActive || !domain.VerifyPassword(password, user.PasswordHash) {
		return nil, errs.ErrInvalidCreds
	}
	access, exp, err := s.jwt.AccessToken(user.ID, string(user.Role))
	if err != nil {
		return nil, err
	}
	refresh, err := s.jwt.RefreshToken(user.ID, string(user.Role))
	if err != nil {
		return nil, err
	}
	return &LoginOutput{
		AccessToken:  access,
		ExpiresIn:    exp,
		RefreshToken: refresh,
		User:         PublicUser{ID: user.ID, Name: user.Name, Role: string(user.Role)},
	}, nil
}

// Refresh menerbitkan access token baru dari refresh token.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*LoginOutput, error) {
	user, err := s.jwt.Parse(ctx, refreshToken)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	existing, err := s.users.FindByID(ctx, user.ID)
	if err != nil || !existing.IsActive {
		return nil, errs.ErrUnauthorized
	}
	access, exp, err := s.jwt.AccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginOutput{
		AccessToken:  access,
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
		User:         PublicUser{ID: user.ID, Name: existing.Name, Role: user.Role},
	}, nil
}
