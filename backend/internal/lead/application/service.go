package application

import (
	"context"
	"regexp"

	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/lead/repository"
	"suzuki-sales/backend/internal/platform/errs"
)

// LeadStore interface persistence lead.
type LeadStore interface {
	List(ctx context.Context, p repository.ListParams) ([]domain.Lead, int, error)
	GetByID(ctx context.Context, id int64) (*domain.Lead, error)
	Create(ctx context.Context, l *domain.Lead) (int64, bool, error)
	UpdateStatus(ctx context.Context, id int64, status domain.LeadStatus, changedBy *int64) error
	AddNote(ctx context.Context, leadID int64, note string, authorID *int64) (int64, error)
	ListNotes(ctx context.Context, leadID int64) ([]domain.Note, error)
	ListTimeline(ctx context.Context, leadID int64) ([]domain.TimelineEvent, error)
}

// Service use case lead.
type Service struct {
	store LeadStore
}

// New membuat lead Service.
func New(store LeadStore) *Service {
	return &Service{store: store}
}

var whatsappRe = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

// CreateInput input create lead.
type CreateInput struct {
	Name        string
	Whatsapp    string
	Email       *string
	Source      domain.LeadSource
	CarID       *int64
	VariantID   *int64
	PromoID     *int64
	SimulationID *int64
	Message     string
	IdempotencyKey string
}

// CreateResult hasil create.
type CreateResult struct {
	ID      int64
	Created bool
	Status  domain.LeadStatus
}

// Create membuat lead; validasi + idempotency.
func (s *Service) Create(ctx context.Context, in CreateInput) (*CreateResult, error) {
	details := map[string]string{}
	if in.Name == "" {
		details["name"] = "required"
	}
	if in.Whatsapp == "" {
		details["whatsapp"] = "required"
	} else if !whatsappRe.MatchString(in.Whatsapp) {
		details["whatsapp"] = "invalid format"
	}
	if in.Email != nil && *in.Email != "" && !regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`).MatchString(*in.Email) {
		details["email"] = "invalid format"
	}
	if !domain.AllSources[in.Source] {
		details["source"] = "invalid source"
	}
	if len(details) > 0 {
		return nil, errs.NewValidation("validation failed", details)
	}

	var idem *string
	if in.IdempotencyKey != "" {
		idem = &in.IdempotencyKey
	}
	lead := &domain.Lead{
		Name: in.Name, Whatsapp: in.Whatsapp, Email: in.Email, Source: in.Source,
		CarID: in.CarID, VariantID: in.VariantID, PromoID: in.PromoID,
		SimulationID: in.SimulationID, Message: in.Message,
		Status: domain.StatusNew, IdempotencyKey: idem,
	}
	id, created, err := s.store.Create(ctx, lead)
	if err != nil {
		return nil, err
	}
	return &CreateResult{ID: id, Created: created, Status: domain.StatusNew}, nil
}

// UpdateStatus mengubah status dengan validasi transisi.
func (s *Service) UpdateStatus(ctx context.Context, id int64, to domain.LeadStatus, changedBy *int64) error {
	current, err := s.store.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !domain.CanTransition(current.Status, to) {
		return errs.ErrInvalidTransition
	}
	return s.store.UpdateStatus(ctx, id, to, changedBy)
}

// AddNote menambah note.
func (s *Service) AddNote(ctx context.Context, leadID int64, note string, authorID *int64) (int64, error) {
	if note == "" {
		return 0, errs.NewValidation("note is required", nil)
	}
	return s.store.AddNote(ctx, leadID, note, authorID)
}

// GetDetail mengambil lead + notes + timeline.
func (s *Service) GetDetail(ctx context.Context, id int64) (*domain.Lead, []domain.Note, []domain.TimelineEvent, error) {
	lead, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	notes, err := s.store.ListNotes(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	timeline, err := s.store.ListTimeline(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	return lead, notes, timeline, nil
}

// List mengambil list lead.
func (s *Service) List(ctx context.Context, p repository.ListParams) ([]domain.Lead, int, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 || p.Limit > 100 {
		p.Limit = 20
	}
	return s.store.List(ctx, p)
}
