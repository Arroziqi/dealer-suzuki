package repository

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/voucher/domain"
)

// VoucherRepository persistence voucher.
type VoucherRepository struct {
	pool *pgxpool.Pool
}

// New membuat VoucherRepository.
func New(pool *pgxpool.Pool) *VoucherRepository {
	return &VoucherRepository{pool: pool}
}

// GenerateCode membuat kode voucher unik acak.
func GenerateCode(prefix string) string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	code := strings.ToUpper(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf))
	if prefix != "" {
		return strings.ToUpper(strings.ReplaceAll(prefix, " ", "")) + code
	}
	return code
}

// Create menyimpan voucher.
func (r *VoucherRepository) Create(ctx context.Context, v *domain.Voucher, createdBy int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO vouchers (code, promo_id, start_date, end_date, status, usage_limit, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		v.Code, v.PromoID, v.StartDate, v.EndDate, v.Status, v.UsageLimit, createdBy,
	).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return 0, errs.ErrConflict
		}
		return 0, err
	}
	return id, nil
}

// Update mengubah voucher.
func (r *VoucherRepository) Update(ctx context.Context, id int64, v *domain.Voucher) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE vouchers SET start_date=$2, end_date=$3, status=$4, usage_limit=$5, updated_at=now()
		WHERE id=$1`,
		id, v.StartDate, v.EndDate, v.Status, v.UsageLimit)
	return err
}

// GetByCode mengambil voucher + promo (untuk display).
func (r *VoucherRepository) GetByCode(ctx context.Context, code string) (*domain.Voucher, error) {
	var v domain.Voucher
	err := r.pool.QueryRow(ctx, `
		SELECT id, code, promo_id, start_date, end_date, status, usage_limit, used_count
		FROM vouchers WHERE code = $1`, code,
	).Scan(&v.ID, &v.Code, &v.PromoID, &v.StartDate, &v.EndDate, &v.Status, &v.UsageLimit, &v.UsedCount)
	if err == pgx.ErrNoRows {
		return nil, errs.ErrNotFound
	}
	return &v, err
}
