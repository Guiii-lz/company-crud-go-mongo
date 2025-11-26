package service_test

import (
	"context"
	"testing"

	"github.com/Guiii-lz/company-crud-go-mongo/internal/models"

	"github.com/Guiii-lz/company-crud-go-mongo/internal/service"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

// fake repo implementing repository.CompanyRepository
type fakeRepo struct{}

func (f *fakeRepo) Create(ctx context.Context, c *models.Company) (*models.Company, error) {
	c.ID = primitive.NewObjectID()
	return c, nil
}

func (f *fakeRepo) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error) {
	return &models.Company{ID: id, Name: "X", RegistrationNumber: "123"}, nil
}
func (f *fakeRepo) List(ctx context.Context, limit, offset int64) ([]*models.Company, error) {
	return []*models.Company{{Name: "X"}}, nil
}
func (f *fakeRepo) Update(ctx context.Context, id primitive.ObjectID, update bson.M) (*models.Company, error) {
	return &models.Company{Name: update["name"].(string)}, nil
}
func (f *fakeRepo) Delete(ctx context.Context, id primitive.ObjectID) error {
	return nil
}

func TestServiceCreate(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	svc := service.NewCompanyService(&fakeRepo{}, logger.Sugar())
	c := &models.Company{Name: "ACME", RegistrationNumber: "123"}
	_, err := svc.Create(context.Background(), c)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
