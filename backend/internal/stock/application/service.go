package application

import (
	"context"

	"suzuki-sales/backend/internal/car/domain"
)

// StockStore persistence stock.
type StockStore interface {
	Update(ctx context.Context, variantID int64, status domain.AvailabilityStatus, quantity *int, updatedBy int64) error
}

// StockService use case stock.
type StockService struct {
	store StockStore
}

// NewStock membuat StockService.
func NewStock(store StockStore) *StockService {
	return &StockService{store: store}
}

// Update memperbarui status stock.
func (s *StockService) Update(ctx context.Context, variantID int64, status domain.AvailabilityStatus, quantity *int, updatedBy int64) error {
	if status == "" {
		status = domain.AvailAvailable
	}
	return s.store.Update(ctx, variantID, status, quantity, updatedBy)
}
