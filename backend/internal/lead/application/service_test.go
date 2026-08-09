package application

import (
	"context"
	"testing"

	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/lead/repository"
	"suzuki-sales/backend/internal/platform/errs"
)

type fakeStore struct {
	createFn func(ctx context.Context, l *domain.Lead) (int64, bool, error)
	getFn    func(ctx context.Context, id int64) (*domain.Lead, error)
	updateFn func(ctx context.Context, id int64, s domain.LeadStatus, b *int64) error
}

func (f *fakeStore) List(context.Context, repository.ListParams) ([]domain.Lead, int, error) { return nil, 0, nil }
func (f *fakeStore) GetByID(ctx context.Context, id int64) (*domain.Lead, error)              { return f.getFn(ctx, id) }
func (f *fakeStore) Create(ctx context.Context, l *domain.Lead) (int64, bool, error)           { return f.createFn(ctx, l) }
func (f *fakeStore) UpdateStatus(ctx context.Context, id int64, s domain.LeadStatus, b *int64) error {
	return f.updateFn(ctx, id, s, b)
}
func (f *fakeStore) AddNote(context.Context, int64, string, *int64) (int64, error) { return 0, nil }
func (f *fakeStore) ListNotes(context.Context, int64) ([]domain.Note, error)       { return nil, nil }
func (f *fakeStore) ListTimeline(context.Context, int64) ([]domain.TimelineEvent, error) { return nil, nil }

func TestCreateValid(t *testing.T) {
	called := false
	svc := New(&fakeStore{createFn: func(_ context.Context, l *domain.Lead) (int64, bool, error) {
		called = true
		if l.Source != domain.SourceProductDetail {
			t.Fatalf("unexpected source %s", l.Source)
		}
		if l.Status != domain.StatusNew {
			t.Fatalf("expected NEW, got %s", l.Status)
		}
		return 1, true, nil
	}})
	_, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "081234567890", Source: domain.SourceProductDetail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("create not called")
	}
}

func TestCreateInvalidWhatsapp(t *testing.T) {
	svc := New(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "abc", Source: domain.SourceProductDetail,
	})
	ve, ok := err.(*errs.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %v", err)
	}
	if _, has := ve.Details["whatsapp"]; !has {
		t.Fatal("expected whatsapp detail")
	}
}

func TestCreateInvalidSource(t *testing.T) {
	svc := New(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{
		Name: "Ahmad", Whatsapp: "081234567890", Source: "unknown",
	})
	if _, ok := err.(*errs.ValidationError); !ok {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestUpdateStatusTransition(t *testing.T) {
	svc := New(&fakeStore{
		getFn: func(_ context.Context, _ int64) (*domain.Lead, error) {
			return &domain.Lead{ID: 1, Status: domain.StatusNew}, nil
		},
		updateFn: func(_ context.Context, _ int64, s domain.LeadStatus, _ *int64) error {
			if s != domain.StatusContacted {
				t.Fatalf("expected CONTACTED, got %s", s)
			}
			return nil
		},
	})
	if err := svc.UpdateStatus(context.Background(), 1, domain.StatusContacted, nil); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateStatusInvalidTransition(t *testing.T) {
	svc := New(&fakeStore{
		getFn: func(_ context.Context, _ int64) (*domain.Lead, error) {
			return &domain.Lead{ID: 1, Status: domain.StatusNew}, nil
		},
	})
	err := svc.UpdateStatus(context.Background(), 1, domain.StatusConverted, nil)
	if err != errs.ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}
