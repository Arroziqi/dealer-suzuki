package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/promo/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

// PromoRepository persistence promo.
type PromoRepository struct {
	pool *pgxpool.Pool
}

// New membuat PromoRepository.
func New(pool *pgxpool.Pool) *PromoRepository {
	return &PromoRepository{pool: pool}
}

// ListParams filter listing promo.
type ListParams struct {
	State string // active | scheduled | expired
	Page  int
	Limit int
}

// List mengambil promo (published + sesuai state) + total.
func (r *PromoRepository) List(ctx context.Context, p ListParams) ([]domain.Promo, int, error) {
	where := `pr.status = 'PUBLISHED'`
	args := []any{}
	switch p.State {
	case "scheduled":
		where += ` AND pr.start_date > now()`
	case "expired":
		where += ` AND pr.end_date < now()`
	default:
		where += ` AND pr.start_date <= now() AND pr.end_date >= now()`
	}
	args = append(args, p.Limit, (p.Page-1)*p.Limit)

	rows, err := r.pool.Query(ctx, `
		SELECT id, title, slug, description, banner_url, benefit, terms, start_date, end_date, status, cta_label, cta_url
		FROM promos pr
		WHERE `+where+`
		ORDER BY pr.start_date DESC
		LIMIT $1 OFFSET $2`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.Promo
	for rows.Next() {
		var pr domain.Promo
		if err := rows.Scan(&pr.ID, &pr.Title, &pr.Slug, &pr.Description, &pr.BannerURL, &pr.Benefit, &pr.Terms,
			&pr.StartDate, &pr.EndDate, &pr.Status, &pr.CTALabel, &pr.CTAURL); err != nil {
			return nil, 0, err
		}
		items = append(items, pr)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM promos WHERE status = 'PUBLISHED' AND start_date <= now() AND end_date >= now()`).Scan(&total)
	return items, total, nil
}

// GetBySlug mengambil promo published by slug.
func (r *PromoRepository) GetBySlug(ctx context.Context, slug string) (*domain.Promo, []int64, error) {
	var pr domain.Promo
	err := r.pool.QueryRow(ctx, `
		SELECT id, title, slug, description, banner_url, benefit, terms, start_date, end_date, status, cta_label, cta_url
		FROM promos WHERE slug = $1 AND status = 'PUBLISHED'`,
		slug,
	).Scan(&pr.ID, &pr.Title, &pr.Slug, &pr.Description, &pr.BannerURL, &pr.Benefit, &pr.Terms,
		&pr.StartDate, &pr.EndDate, &pr.Status, &pr.CTALabel, &pr.CTAURL)
	if err == pgx.ErrNoRows {
		return nil, nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	rows, err := r.pool.Query(ctx, `SELECT car_id FROM promo_cars WHERE promo_id = $1`, pr.ID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var carIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, nil, err
		}
		carIDs = append(carIDs, id)
	}
	return &pr, carIDs, rows.Err()
}

// Create membuat promo.
func (r *PromoRepository) Create(ctx context.Context, pr *domain.Promo, carIDs []int64, createdBy int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO promos (title, slug, description, banner_url, benefit, terms, start_date, end_date, status, cta_label, cta_url, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$12)
		RETURNING id`,
		pr.Title, pr.Slug, pr.Description, pr.BannerURL, pr.Benefit, pr.Terms,
		pr.StartDate, pr.EndDate, pr.Status, pr.CTALabel, pr.CTAURL, createdBy,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	for _, cid := range carIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO promo_cars (promo_id, car_id) VALUES ($1, $2)`, id, cid); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// Update mengubah promo (termasuk publish/unpublish via status).
func (r *PromoRepository) Update(ctx context.Context, id int64, pr *domain.Promo, updatedBy int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE promos SET title=$2, description=$3, banner_url=$4, benefit=$5, terms=$6, start_date=$7, end_date=$8, status=$9, cta_label=$10, cta_url=$11, updated_by=$12, updated_at=now()
		WHERE id=$1`,
		id, pr.Title, pr.Description, pr.BannerURL, pr.Benefit, pr.Terms,
		pr.StartDate, pr.EndDate, pr.Status, pr.CTALabel, pr.CTAURL, updatedBy)
	return err
}
