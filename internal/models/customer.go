package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Customer struct {
	ID      primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name    string             `json:"name" bson:"name,omitempty" binding:"required"`
	Email   string             `json:"email" bson:"email,omitempty" binding:"required,email"`
	Phone   string             `json:"phone" bson:"phone,omitempty" binding:"required,e164"`
	Address string             `json:"address" bson:"address,omitempty" binding:"required"`
	City    string             `json:"city" bson:"city,omitempty" binding:"required"`
	Zip     string             `json:"zip" bson:"zip,omitempty" binding:"required"`
}
