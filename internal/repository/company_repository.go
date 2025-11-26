package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Guiii-lz/company-crud-go-mongo/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("company not found")

type CompanyRepository interface {
	Create(ctx context.Context, c *models.Company) (*models.Company, error)
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error)
	List(ctx context.Context, limit, offset int64) ([]*models.Company, error)
	Update(ctx context.Context, id primitive.ObjectID, update bson.M) (*models.Company, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
}

type mongoCompanyRepository struct {
	collection *mongo.Collection
}

func NewMongoCompanyRepository(db *mongo.Database) CompanyRepository {
	return &mongoCompanyRepository{collection: db.Collection("companies")}
}

func (r *mongoCompanyRepository) Create(ctx context.Context, c *models.Company) (*models.Company, error) {
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	res, err := r.collection.InsertOne(ctx, c)
	if err != nil {
		return nil, err
	}
	c.ID = res.InsertedID.(primitive.ObjectID)
	return c, nil
}

func (r *mongoCompanyRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Company, error) {
	var c models.Company
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *mongoCompanyRepository) List(ctx context.Context, limit, offset int64) ([]*models.Company, error) {
	findOpts := options.Find()
	if limit > 0 {
		findOpts.SetLimit(limit)
	}
	if offset > 0 {
		findOpts.SetSkip(offset)
	}
	cur, err := r.collection.Find(ctx, bson.M{}, findOpts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []*models.Company
	for cur.Next(ctx) {
		var c models.Company
		if err := cur.Decode(&c); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, nil
}

func (r *mongoCompanyRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) (*models.Company, error) {
	update["updated_at"] = time.Now().UTC()
	res := r.collection.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": update}, options.FindOneAndUpdate().SetReturnDocument(options.After))
	if res.Err() == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	var c models.Company
	if err := res.Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *mongoCompanyRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
