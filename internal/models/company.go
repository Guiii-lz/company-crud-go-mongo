package models

import (
	"time"
	
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Company struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name               string             `bson:"name" json:"name" validate:"required,min=2,max=200"`
	RegistrationNumber string             `bson:"registration_number" json:"registration_number" validate:"required"`
	Address            string             `bson:"address,omitempty" json:"address,omitempty"`
	CreatedAt          time.Time          `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt          time.Time          `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}
