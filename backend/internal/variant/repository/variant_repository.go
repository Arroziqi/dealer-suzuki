package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

// VariantRepository persistence variant.
type VariantRepository struct {
	pool *pgxpool.Pool
}

// NewVariant membuat VariantRepository.
func NewVariant(pool *pgxpool.Pool) *VariantRepository {
	return &VariantRepository{pool: pool}
}

// Create menyimpan variant + row stock default.
func (r *VariantRepository) Create(ctx context.Context, v *domain.Variant) (int64, error) {
	specs, err := json.Marshal(v.Specs)
	if err != nil {
		return 0, err
	}
	var id int64
	err = r.pool.QueryRow(ctx, `
		INSERT INTO variants (car_id, name, price, transmission, color, specs)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		v.CarID, v.Name, v.Price, v.Transmission, v.Color, specs,
	).Scan(&id)
	if err != nil {
		return 0, errs.ErrConflict
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO stocks (variant_id) VALUES ($1)`, id)
	return id, err
}

// Update mengubah variant.
func (r *VariantRepository) Update(ctx context.Context, id int64, v *domain.Variant) error {
	specs, err := json.Marshal(v.Specs)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE variants SET name = $2, price = $3, transmission = $4, color = $5, specs = $6, updated_at = now()
		WHERE id = $1`,
		id, v.Name, v.Price, v.Transmission, v.Color, specs)
	return err
}
