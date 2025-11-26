package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Guiii-lz/company-crud-go-mongo/internal/handlers"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type stubService struct{}

func (s *stubService) Create(ctx context.Context, c *models.Company) (*models.Company, error) {
	c.ID = primitive.NewObjectID()
	return c, nil
}

func (s *stubService) Get(ctx context.Context, id string) (*models.Company, error) {
	return &models.Company{Name: "X", RegistrationNumber: "1"}, nil
}
func (s *stubService) List(ctx context.Context, limit, offset int64) ([]*models.Company, error) {
	return []*models.Company{{Name: "X"}}, nil
}
func (s *stubService) Update(ctx context.Context, id string, c *models.Company) (*models.Company, error) {
	return &models.Company{Name: c.Name}, nil
}
func (s *stubService) Delete(ctx context.Context, id string) error { return nil }

func TestCreateHandler(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	h := handlers.NewCompanyHandler(&stubService{}, logger.Sugar())
	req := httptest.NewRequest("POST", "/api/v1/companies", strings.NewReader(`{"name":"X","registration_number":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.CreateCompany(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rr.Code)
	}
}
