package application

import (
	"context"
	"strings"

	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/car/repository"
)

// CarStore interface persistence car.
type CarStore interface {
	List(ctx context.Context, p repository.ListParams) ([]domain.CarListItem, int, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Car, []domain.Variant, []repository.PromoRef, error)
	Create(ctx context.Context, c *domain.Car, createdBy int64) (int64, error)
	Update(ctx context.Context, id int64, name, category, shortDesc, desc string, status domain.CarStatus, updatedBy int64) error
	Archive(ctx context.Context, id, updatedBy int64) error
}

// Service use case car.
type Service struct {
	cars CarStore
}

// New membuat car Service.
func New(cars CarStore) *Service {
	return &Service{cars: cars}
}

// Slugify membuat slug sederhana dari nama.
func Slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	replacer := strings.NewReplacer(" ", "-", "_", "-", "/", "-", "\\", "-")
	s = replacer.Replace(s)
	return s
}

// ListCarsUseCase memvalidasi + mengambil list.
func (s *Service) List(ctx context.Context, p repository.ListParams) ([]domain.CarListItem, int, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 || p.Limit > 100 {
		p.Limit = 20
	}
	return s.cars.List(ctx, p)
}

// GetBySlug mengambil detail.
func (s *Service) GetBySlug(ctx context.Context, slug string) (*domain.Car, []domain.Variant, []repository.PromoRef, error) {
	return s.cars.GetBySlug(ctx, slug)
}

// Create membuat car dengan slug otomatis.
func (s *Service) Create(ctx context.Context, c *domain.Car, createdBy int64) (int64, error) {
	if c.Slug == "" {
		c.Slug = Slugify(c.Name)
	}
	if c.Status == "" {
		c.Status = domain.CarDraft
	}
	return s.cars.Create(ctx, c, createdBy)
}

// Update memperbarui car.
func (s *Service) Update(ctx context.Context, id int64, c *domain.Car, updatedBy int64) error {
	return s.cars.Update(ctx, id, c.Name, c.Category, c.ShortDescription, c.Description, c.Status, updatedBy)
}

// Archive mengarsipkan car.
func (s *Service) Archive(ctx context.Context, id, updatedBy int64) error {
	return s.cars.Archive(ctx, id, updatedBy)
}
