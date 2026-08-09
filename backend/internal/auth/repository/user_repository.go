package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/auth/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

// UserRepository persistence untuk user.
type UserRepository struct {
	pool *pgxpool.Pool
}

// New membuat UserRepository.
func New(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// FindByEmail mengambil user aktif berdasarkan email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, role, name, email, password_hash, is_active FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Role, &u.Name, &u.Email, &u.PasswordHash, &u.IsActive)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return &u, nil
}

// FindByID mengambil user berdasarkan id.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, role, name, email, password_hash, is_active FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Role, &u.Name, &u.Email, &u.PasswordHash, &u.IsActive)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return &u, nil
}
