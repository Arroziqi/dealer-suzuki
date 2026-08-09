package application

import (
	"context"
	"testing"

	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

func TestCreateEmptyName(t *testing.T) {
	svc := New(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{
		Whatsapp: "081234567890", Source: domain.SourcePromo,
	})
	ve, ok := err.(*errs.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %v", err)
	}
	if _, has := ve.Details["name"]; !has {
		t.Fatal("expected name detail")
	}
}

func TestCreateInvalidEmail(t *testing.T) {
	email := "not-an-email"
	svc := New(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "081234567890", Email: &email, Source: domain.SourcePromo,
	})
	if _, ok := err.(*errs.ValidationError); !ok {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestCreateCarriesIdempotencyKey(t *testing.T) {
	var gotKey *string
	svc := New(&fakeStore{createFn: func(_ context.Context, l *domain.Lead) (int64, bool, error) {
		gotKey = l.IdempotencyKey
		return 5, true, nil
	}})
	res, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "081234567890", Source: domain.SourcePromo, IdempotencyKey: "abc-123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ID != 5 {
		t.Fatalf("expected id 5, got %d", res.ID)
	}
	if gotKey == nil || *gotKey != "abc-123" {
		t.Fatalf("expected idempotency key abc-123, got %v", gotKey)
	}
}

func TestCreateReplayReturnsCreatedFalse(t *testing.T) {
	svc := New(&fakeStore{createFn: func(_ context.Context, _ *domain.Lead) (int64, bool, error) {
		return 5, false, nil
	}})
	res, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "081234567890", Source: domain.SourcePromo, IdempotencyKey: "abc-123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created {
		t.Fatal("expected Created=false on replay")
	}
}

func TestAddNoteEmpty(t *testing.T) {
	svc := New(&fakeStore{})
	_, err := svc.AddNote(context.Background(), 1, "", nil)
	if _, ok := err.(*errs.ValidationError); !ok {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestGetDetailNotFound(t *testing.T) {
	svc := New(&fakeStore{getFn: func(_ context.Context, _ int64) (*domain.Lead, error) {
		return nil, errs.ErrNotFound
	}})
	_, _, _, err := svc.GetDetail(context.Background(), 1)
	if err != errs.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
