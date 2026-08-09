package application

import (
	"context"
	"testing"
	"time"

	"suzuki-sales/backend/internal/auth/domain"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
)

func TestLoginUnknownEmail(t *testing.T) {
	repo := &fakeUserRepo{byEmail: map[string]*domain.User{}, byID: map[int64]*domain.User{}}
	svc := New(repo, httpapi.NewJWTService("test-secret", time.Minute, time.Hour))
	_, err := svc.Login(context.Background(), "nobody@x.com", "x")
	if err != errs.ErrInvalidCreds {
		t.Fatalf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestRefreshValid(t *testing.T) {
	svc := newTestService()
	login, err := svc.Login(context.Background(), "admin@suzuki.co.id", "secret123")
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.Refresh(context.Background(), login.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if out.AccessToken == "" {
		t.Fatal("expected new access token")
	}
}

func TestRefreshUnknownUser(t *testing.T) {
	jwt := httpapi.NewJWTService("test-secret", time.Minute, time.Hour)
	token, _ := jwt.RefreshToken(999, "SALES")
	repo := &fakeUserRepo{byID: map[int64]*domain.User{}}
	svc := New(repo, jwt)
	_, err := svc.Refresh(context.Background(), token)
	if err != errs.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}
