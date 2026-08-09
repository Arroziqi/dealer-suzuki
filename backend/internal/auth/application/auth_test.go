package application

import (
	"context"
	"testing"
	"time"

	"suzuki-sales/backend/internal/auth/domain"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
)

type fakeUserRepo struct {
	byEmail map[string]*domain.User
	byID    map[int64]*domain.User
}

func (f *fakeUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) FindByID(_ context.Context, id int64) (*domain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

func newTestService() *Service {
	hash, _ := domain.HashPassword("secret123")
	repo := &fakeUserRepo{
		byEmail: map[string]*domain.User{
			"admin@suzuki.co.id": {ID: 1, Role: domain.RoleAdmin, Name: "Admin", Email: "admin@suzuki.co.id", PasswordHash: hash, IsActive: true},
		},
		byID: map[int64]*domain.User{
			1: {ID: 1, Role: domain.RoleAdmin, Name: "Admin", Email: "admin@suzuki.co.id", PasswordHash: hash, IsActive: true},
		},
	}
	jwt := httpapi.NewJWTService("test-secret", 15*time.Minute, 7*24*time.Hour)
	return New(repo, jwt)
}

func TestLoginSuccess(t *testing.T) {
	svc := newTestService()
	out, err := svc.Login(context.Background(), "admin@suzuki.co.id", "secret123")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if out.AccessToken == "" || out.RefreshToken == "" {
		t.Fatal("expected tokens")
	}
	if out.User.Role != "ADMIN" {
		t.Fatalf("expected ADMIN role, got %s", out.User.Role)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc := newTestService()
	_, err := svc.Login(context.Background(), "admin@suzuki.co.id", "wrong")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoginInactiveUser(t *testing.T) {
	hash, _ := domain.HashPassword("x")
	svc := New(&fakeUserRepo{
		byEmail: map[string]*domain.User{
			"sales@suzuki.co.id": {ID: 2, Role: domain.RoleSales, Email: "sales@suzuki.co.id", PasswordHash: hash, IsActive: false},
		},
		byID: map[int64]*domain.User{},
	}, httpapi.NewJWTService("test-secret", time.Minute, time.Hour))
	_, err := svc.Login(context.Background(), "sales@suzuki.co.id", "x")
	if err == nil {
		t.Fatal("expected error for inactive user")
	}
}

func TestRefreshInvalidToken(t *testing.T) {
	svc := newTestService()
	_, err := svc.Refresh(context.Background(), "not-a-token")
	if err == nil {
		t.Fatal("expected error")
	}
}
