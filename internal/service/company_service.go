package service

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/models"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/repository"
	"go.uber.org/zap"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrInvalidID = errors.New("invalid id")

type CompanyService interface {
	Create(ctx context.Context, c *models.Company) (*models.Company, error)
	Get(ctx context.Context, id string) (*models.Company, error)
	List(ctx context.Context, limit, offset int64) ([]*models.Company, error)
	Update(ctx context.Context, id string, c *models.Company) (*models.Company, error)
	Delete(ctx context.Context, id string) error
}

type companyService struct {
	repo repository.CompanyRepository
	log  *zap.SugaredLogger
	v    *validator.Validate
}

func NewCompanyService(r repository.CompanyRepository, logger *zap.SugaredLogger) CompanyService {
	return &companyService{
		repo: r,
		log:  logger,
		v:    validator.New(),
	}
}

func (s *companyService) Create(ctx context.Context, c *models.Company) (*models.Company, error) {
	if err := s.v.Struct(c); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, c)
}

func (s *companyService) Get(ctx context.Context, id string) (*models.Company, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}
	return s.repo.GetByID(ctx, oid)
}

func (s *companyService) List(ctx context.Context, limit, offset int64) ([]*models.Company, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *companyService) Update(ctx context.Context, id string, c *models.Company) (*models.Company, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidID
	}
	if err := s.v.Struct(c); err != nil {
		return nil, err
	}
	update := map[string]interface{}{
		"name":                c.Name,
		"registration_number": c.RegistrationNumber,
		"address":             c.Address,
	}
	return s.repo.Update(ctx, oid, update)
}

func (s *companyService) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}
	return s.repo.Delete(ctx, oid)
}
