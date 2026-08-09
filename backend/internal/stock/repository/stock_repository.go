package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/car/domain"
)

// StockRepository persistence stock.
type StockRepository struct {
	pool *pgxpool.Pool
}

// NewStock membuat StockRepository.
func NewStock(pool *pgxpool.Pool) *StockRepository {
	return &StockRepository{pool: pool}
}

// Update mengubah status stock variant.
func (r *StockRepository) Update(ctx context.Context, variantID int64, status domain.AvailabilityStatus, quantity *int, updatedBy int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO stocks (variant_id, status, quantity, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (variant_id) DO UPDATE SET status = EXCLUDED.status, quantity = EXCLUDED.quantity, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		variantID, status, quantity, updatedBy)
	return err
}
