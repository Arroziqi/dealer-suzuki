package application

import (
	"context"
	"time"

	"suzuki-sales/backend/internal/promo/domain"
	"suzuki-sales/backend/internal/promo/repository"
)

// PromoStore interface persistence promo.
type PromoStore interface {
	List(ctx context.Context, p repository.ListParams) ([]domain.Promo, int, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Promo, []int64, error)
	Create(ctx context.Context, pr *domain.Promo, carIDs []int64, createdBy int64) (int64, error)
	Update(ctx context.Context, id int64, pr *domain.Promo, updatedBy int64) error
}

// Service use case promo.
type Service struct {
	store PromoStore
	now   func() time.Time
}

// New membuat promo Service.
func New(store PromoStore) *Service {
	return &Service{store: store, now: time.Now}
}

// Now accessor waktu (untuk test).
func (s *Service) Now() time.Time { return s.now() }

// List mengambil list promo + meta.
func (s *Service) List(ctx context.Context, p repository.ListParams) ([]domain.Promo, int, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 || p.Limit > 100 {
		p.Limit = 20
	}
	return s.store.List(ctx, p)
}

// GetBySlug mengambil detail promo.
func (s *Service) GetBySlug(ctx context.Context, slug string) (*domain.Promo, []int64, error) {
	return s.store.GetBySlug(ctx, slug)
}

// Create membuat promo draft.
func (s *Service) Create(ctx context.Context, pr *domain.Promo, carIDs []int64, createdBy int64) (int64, error) {
	if pr.Slug == "" {
		pr.Slug = slugify(pr.Title)
	}
	if pr.Status == "" {
		pr.Status = domain.PromoDraft
	}
	return s.store.Create(ctx, pr, carIDs, createdBy)
}

// Update mengubah promo.
func (s *Service) Update(ctx context.Context, id int64, pr *domain.Promo, updatedBy int64) error {
	return s.store.Update(ctx, id, pr, updatedBy)
}

func slugify(s string) string {
	out := ""
	prevSpace := true
	for _, r := range s {
		lower := r
		if r >= 'A' && r <= 'Z' {
			lower = r + 32
		}
		if lower == ' ' || lower == '_' || lower == '/' {
			if !prevSpace {
				out += "-"
				prevSpace = true
			}
			continue
		}
		out += string(lower)
		prevSpace = false
	}
	return out
}
