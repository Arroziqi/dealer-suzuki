package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/simulation/domain"
)

// SimulationRepository persistence simulasi.
type SimulationRepository struct {
	pool *pgxpool.Pool
}

// New membuat SimulationRepository.
func New(pool *pgxpool.Pool) *SimulationRepository {
	return &SimulationRepository{pool: pool}
}

// Save menyimpan hasil simulasi.
func (r *SimulationRepository) Save(ctx context.Context, in domain.SimulationInput, res domain.SimulationResult) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO simulations (car_id, variant_id, price, dp, tenor, interest_rate, installment)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		in.CarID, in.VariantID, res.Price, res.DP, res.Tenor, res.InterestRate, res.Installment,
	).Scan(&id)
	return id, err
}
