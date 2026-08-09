package application

import (
	"context"
	"testing"

	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/lead/repository"
	"suzuki-sales/backend/internal/platform/errs"
)

func TestListRuns(t *testing.T) {
	svc := New(&fakeStore{})
	_, total, err := svc.List(context.Background(), repository.ListParams{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("expected 0, got %d", total)
	}
}

func TestGetDetailFull(t *testing.T) {
	svc := New(&fakeStore{
		getFn: func(_ context.Context, _ int64) (*domain.Lead, error) {
			return &domain.Lead{ID: 1, Status: domain.StatusNew}, nil
		},
	})
	lead, _, _, err := svc.GetDetail(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if lead.ID != 1 {
		t.Fatal("expected lead id 1")
	}
}

func TestUpdateStatusNotFound(t *testing.T) {
	svc := New(&fakeStore{getFn: func(_ context.Context, _ int64) (*domain.Lead, error) {
		return nil, errs.ErrNotFound
	}})
	err := svc.UpdateStatus(context.Background(), 1, domain.StatusContacted, nil)
	if err != errs.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
