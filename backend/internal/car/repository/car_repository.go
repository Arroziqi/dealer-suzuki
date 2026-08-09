package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

// CarRepository persistence katalog mobil.
type CarRepository struct {
	pool *pgxpool.Pool
}

// New membuat CarRepository.
func New(pool *pgxpool.Pool) *CarRepository {
	return &CarRepository{pool: pool}
}

// ListParams filter listing.
type ListParams struct {
	Category     string
	Availability string
	MinPrice     int64
	MaxPrice     int64
	Transmission string
	Page         int
	Limit        int
}

// List mengambil daftar car published + total.
func (r *CarRepository) List(ctx context.Context, p ListParams) ([]domain.CarListItem, int, error) {
	offset := (p.Page - 1) * p.Limit
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.slug, c.name, c.category, c.short_description,
		       COALESCE((SELECT MIN(v.price) FROM variants v WHERE v.car_id = c.id), 0) AS starting_price,
		       COALESCE((SELECT ci.url FROM car_images ci WHERE ci.car_id = c.id ORDER BY ci.position LIMIT 1), '') AS image,
		       c.status,
		       COALESCE((SELECT s.status FROM stocks s JOIN variants v ON v.id = s.variant_id WHERE v.car_id = c.id LIMIT 1), 'AVAILABLE') AS availability,
		       EXISTS(SELECT 1 FROM promo_cars pc JOIN promos pr ON pr.id = pc.promo_id WHERE pc.car_id = c.id AND pr.status = 'PUBLISHED' AND pr.start_date <= now() AND pr.end_date >= now()) AS has_promo
		FROM cars c
		WHERE c.status = 'PUBLISHED'
		ORDER BY c.name
		LIMIT $1 OFFSET $2`,
		p.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.CarListItem
	for rows.Next() {
		var it domain.CarListItem
		if err := rows.Scan(&it.ID, &it.Slug, &it.Name, &it.Category, &it.ShortDescription, &it.StartingPrice, &it.Image, &it.Status, &it.Availability, &it.HasPromo); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM cars WHERE status = 'PUBLISHED'`).Scan(&total)
	return items, total, nil
}

// GetBySlug mengambil detail car + images + variants + promos.
func (r *CarRepository) GetBySlug(ctx context.Context, slug string) (*domain.Car, []domain.Variant, []PromoRef, error) {
	var c domain.Car
	err := r.pool.QueryRow(ctx,
		`SELECT id, slug, name, category, short_description, description, status FROM cars WHERE slug = $1 AND status = 'PUBLISHED'`,
		slug,
	).Scan(&c.ID, &c.Slug, &c.Name, &c.Category, &c.ShortDescription, &c.Description, &c.Status)
	if err == pgx.ErrNoRows {
		return nil, nil, nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, nil, nil, err
	}

	// images
	imgRows, err := r.pool.Query(ctx, `SELECT url, position FROM car_images WHERE car_id = $1 ORDER BY position`, c.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img domain.CarImage
		if err := imgRows.Scan(&img.URL, &img.Position); err != nil {
			return nil, nil, nil, err
		}
		c.Images = append(c.Images, img)
	}

	// variants + stock
	var variants []domain.Variant
	vRows, err := r.pool.Query(ctx, `
		SELECT v.id, v.car_id, v.name, v.price, v.transmission, v.color, v.specs,
		       COALESCE(s.status, 'AVAILABLE')
		FROM variants v
		LEFT JOIN stocks s ON s.variant_id = v.id
		WHERE v.car_id = $1 AND v.is_active = TRUE
		ORDER BY v.name`, c.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer vRows.Close()
	for vRows.Next() {
		var v domain.Variant
		if err := vRows.Scan(&v.ID, &v.CarID, &v.Name, &v.Price, &v.Transmission, &v.Color, &v.Specs, &v.Availability); err != nil {
			return nil, nil, nil, err
		}
		variants = append(variants, v)
	}

	promos, err := r.ListPromosByCar(ctx, c.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	return &c, variants, promos, nil
}

// Create menyimpan car baru, return id.
func (r *CarRepository) Create(ctx context.Context, c *domain.Car, createdBy int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO cars (slug, name, category, short_description, description, status, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		RETURNING id`,
		c.Slug, c.Name, c.Category, c.ShortDescription, c.Description, c.Status, createdBy,
	).Scan(&id)
	return id, err
}

// Update mengubah field car (partial via struct pointer non-nil pada kolom yang di-set).
func (r *CarRepository) Update(ctx context.Context, id int64, name, category, shortDesc, desc string, status domain.CarStatus, updatedBy int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE cars SET name = $2, category = $3, short_description = $4, description = $5, status = $6, updated_by = $7, updated_at = now()
		WHERE id = $1`,
		id, name, category, shortDesc, desc, status, updatedBy)
	return err
}

// Archive soft delete: status → ARCHIVED.
func (r *CarRepository) Archive(ctx context.Context, id, updatedBy int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE cars SET status = 'ARCHIVED', updated_by = $2, updated_at = now() WHERE id = $1`,
		id, updatedBy)
	return err
}

// PromoRef referensi promo pada detail car.
type PromoRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	State string `json:"state"`
}

// ListPromosByCar promo aktif untuk car.
func (r *CarRepository) ListPromosByCar(ctx context.Context, carID int64) ([]PromoRef, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT pr.id, pr.title, pr.slug,
		       CASE WHEN pr.start_date > now() THEN 'SCHEDULED' WHEN pr.end_date < now() THEN 'EXPIRED' ELSE 'ACTIVE' END AS state
		FROM promos pr
		JOIN promo_cars pc ON pc.promo_id = pr.id
		WHERE pc.car_id = $1 AND pr.status = 'PUBLISHED' AND pr.start_date <= now() AND pr.end_date >= now()`,
		carID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PromoRef
	for rows.Next() {
		var p PromoRef
		if err := rows.Scan(&p.ID, &p.Title, &p.Slug, &p.State); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
