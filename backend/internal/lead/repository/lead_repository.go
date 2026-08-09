package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/platform/errs"
)

// LeadRepository persistence lead.
type LeadRepository struct {
	pool *pgxpool.Pool
}

// New membuat LeadRepository.
func New(pool *pgxpool.Pool) *LeadRepository {
	return &LeadRepository{pool: pool}
}

// ListParams filter lead.
type ListParams struct {
	Status   string
	Source   string
	Page     int
	Limit    int
}

// List mengambil lead list + total.
func (r *LeadRepository) List(ctx context.Context, p ListParams) ([]domain.Lead, int, error) {
	where := `1=1`
	var filterArgs []any
	if p.Status != "" {
		filterArgs = append(filterArgs, p.Status)
		where += ` AND status = $` + itoa(len(filterArgs))
	}
	if p.Source != "" {
		filterArgs = append(filterArgs, p.Source)
		where += ` AND source = $` + itoa(len(filterArgs))
	}
	args := append(append([]any{}, filterArgs...), p.Limit, (p.Page-1)*p.Limit)
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, whatsapp, email, source, car_id, variant_id, promo_id, simulation_id, message, status, assigned_sales_id, created_at, updated_at
		FROM leads WHERE `+where+` ORDER BY created_at DESC LIMIT $`+itoa(len(filterArgs)+1)+` OFFSET $`+itoa(len(filterArgs)+2), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []domain.Lead
	for rows.Next() {
		var l domain.Lead
		if err := rows.Scan(&l.ID, &l.Name, &l.Whatsapp, &l.Email, &l.Source, &l.CarID, &l.VariantID, &l.PromoID,
			&l.SimulationID, &l.Message, &l.Status, &l.AssignedSalesID, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM leads WHERE `+where, filterArgs...).Scan(&total)
	return items, total, nil
}

// GetByID mengambil lead by id.
func (r *LeadRepository) GetByID(ctx context.Context, id int64) (*domain.Lead, error) {
	var l domain.Lead
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, whatsapp, email, source, car_id, variant_id, promo_id, simulation_id, message, status, assigned_sales_id, created_at, updated_at
		FROM leads WHERE id = $1`, id,
	).Scan(&l.ID, &l.Name, &l.Whatsapp, &l.Email, &l.Source, &l.CarID, &l.VariantID, &l.PromoID,
		&l.SimulationID, &l.Message, &l.Status, &l.AssignedSalesID, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return &l, nil
}

// Create menyimpan lead + timeline + notification dalam satu transaksi.
// Mengembalikan created flag: false bila idempotency key sudah ada.
func (r *LeadRepository) Create(ctx context.Context, l *domain.Lead) (int64, bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// cek idempotency
	if l.IdempotencyKey != nil {
		var existing int64
		err := tx.QueryRow(ctx, `SELECT id FROM leads WHERE idempotency_key = $1`, *l.IdempotencyKey).Scan(&existing)
		if err == nil {
			return existing, false, nil
		}
	}

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO leads (name, whatsapp, email, source, car_id, variant_id, promo_id, simulation_id, message, status, idempotency_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
		l.Name, l.Whatsapp, l.Email, l.Source, l.CarID, l.VariantID, l.PromoID, l.SimulationID,
		l.Message, l.Status, l.IdempotencyKey,
	).Scan(&id)
	if err != nil {
		return 0, false, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO lead_timeline (lead_id, event, description) VALUES ($1, 'created', $2)`, id, "Lead created"); err != nil {
		return 0, false, err
	}

	// notifikasi new lead untuk semua user role SALES
	if _, err := tx.Exec(ctx, `
		INSERT INTO notifications (user_id, type, title, message, data)
		SELECT u.id, 'new_lead', $2, $3, jsonb_build_object('lead_id', $1)
		FROM users u WHERE u.role = 'SALES' AND u.is_active = TRUE`,
		id, "Lead baru dari "+l.Name, l.Name+" · "+string(l.Source)); err != nil {
		return 0, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// UpdateStatus mengubah status + timeline event.
func (r *LeadRepository) UpdateStatus(ctx context.Context, id int64, status domain.LeadStatus, changedBy *int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `UPDATE leads SET status = $2, updated_at = now() WHERE id = $1`, id, status); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO lead_timeline (lead_id, event, description, created_by) VALUES ($1, 'status_changed', $2, $3)`,
		id, "Status → "+string(status), changedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// AddNote menambah note + timeline.
func (r *LeadRepository) AddNote(ctx context.Context, leadID int64, note string, authorID *int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO lead_notes (lead_id, note, author_id) VALUES ($1, $2, $3) RETURNING id`,
		leadID, note, authorID).Scan(&id); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO lead_timeline (lead_id, event, description, created_by) VALUES ($1, 'note_added', 'Note added', $2)`,
		leadID, authorID); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// ListNotes mengambil notes lead.
func (r *LeadRepository) ListNotes(ctx context.Context, leadID int64) ([]domain.Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT n.id, n.lead_id, n.note, n.author_id, n.created_at FROM lead_notes n WHERE n.lead_id = $1 ORDER BY n.created_at ASC`,
		leadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Note
	for rows.Next() {
		var n domain.Note
		if err := rows.Scan(&n.ID, &n.LeadID, &n.Note, &n.AuthorID, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ListTimeline mengambil timeline lead.
func (r *LeadRepository) ListTimeline(ctx context.Context, leadID int64) ([]domain.TimelineEvent, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT event, description, created_by, created_at FROM lead_timeline WHERE lead_id = $1 ORDER BY created_at ASC`,
		leadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TimelineEvent
	for rows.Next() {
		var e domain.TimelineEvent
		if err := rows.Scan(&e.Event, &e.Description, &e.CreatedBy, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}
