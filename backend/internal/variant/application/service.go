package application

import (
	"context"

	"suzuki-sales/backend/internal/car/domain"
)

// VariantStore persistence variant.
type VariantStore interface {
	Create(ctx context.Context, v *domain.Variant) (int64, error)
	Update(ctx context.Context, id int64, v *domain.Variant) error
}

// VariantService use case variant.
type VariantService struct {
	store VariantStore
}

// NewVariant membuat VariantService.
func NewVariant(store VariantStore) *VariantService {
	return &VariantService{store: store}
}

// Create membuat variant.
func (s *VariantService) Create(ctx context.Context, v *domain.Variant) (int64, error) {
	if v.Specs == nil {
		v.Specs = map[string]any{}
	}
	return s.store.Create(ctx, v)
}

// Update memperbarui variant.
func (s *VariantService) Update(ctx context.Context, id int64, v *domain.Variant) error {
	return s.store.Update(ctx, id, v)
}
