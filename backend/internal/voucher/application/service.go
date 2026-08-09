package application

import (
	"context"

	"suzuki-sales/backend/internal/voucher/domain"
	"suzuki-sales/backend/internal/voucher/repository"
)

// VoucherStore interface persistence voucher.
type VoucherStore interface {
	Create(ctx context.Context, v *domain.Voucher, createdBy int64) (int64, error)
	Update(ctx context.Context, id int64, v *domain.Voucher) error
	GetByCode(ctx context.Context, code string) (*domain.Voucher, error)
}

// Service use case voucher.
type Service struct {
	store VoucherStore
}

// New membuat voucher Service.
func New(store VoucherStore) *Service {
	return &Service{store: store}
}

// Create membuat voucher; code kosong → generate otomatis.
func (s *Service) Create(ctx context.Context, v *domain.Voucher, prefix string, createdBy int64) (int64, error) {
	if v.Code == "" {
		v.Code = repository.GenerateCode(prefix)
	}
	if v.Status == "" {
		v.Status = domain.VoucherActive
	}
	return s.store.Create(ctx, v, createdBy)
}

// Update mengubah voucher.
func (s *Service) Update(ctx context.Context, id int64, v *domain.Voucher) error {
	return s.store.Update(ctx, id, v)
}

// GetByCode mengambil voucher.
func (s *Service) GetByCode(ctx context.Context, code string) (*domain.Voucher, error) {
	return s.store.GetByCode(ctx, code)
}
