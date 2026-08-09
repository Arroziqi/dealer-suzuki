package application

import (
	"context"

	"suzuki-sales/backend/internal/simulation/domain"
)

// SimulationSaver menyimpan hasil simulasi.
type SimulationSaver interface {
	Save(ctx context.Context, in domain.SimulationInput, res domain.SimulationResult) (int64, error)
}

// Service use case simulasi.
type Service struct {
	saver SimulationSaver
}

// New membuat simulasi Service.
func New(saver SimulationSaver) *Service {
	return &Service{saver: saver}
}

// Run menghitung + menyimpan simulasi.
func (s *Service) Run(ctx context.Context, in domain.SimulationInput) (*domain.SimulationResult, int64, error) {
	res, err := domain.Calculate(in)
	if err != nil {
		return nil, 0, err
	}
	id, err := s.saver.Save(ctx, in, *res)
	if err != nil {
		return nil, 0, err
	}
	return res, id, nil
}
