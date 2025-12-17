package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SalesOrder struct {
	ID              primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber     string             `json:"order_number" bson:"order_number,omitempty" binding:"required"`
	OrderDate       string             `json:"order_date" bson:"order_date,omitempty"`
	CustomerID      primitive.ObjectID `json:"customer_id" bson:"customer_id,omitempty" binding:"required"`
	CustomerName    string             `json:"customer_name" bson:"customer_name,omitempty" binding:"required"`
	CustomerAddress string             `json:"customer_address" bson:"customer_address,omitempty" binding:"required"`
	CustomerCity    string             `json:"customer_city" bson:"customer_city,omitempty" binding:"required"`
	CustomerZip     string             `json:"customer_zip" bson:"customer_zip,omitempty" binding:"required"`
	Items           []SalesOrderItem   `json:"items" bson:"items" binding:"required,min=1,dive"`
	TotalAmount     float64            `json:"total_amount" bson:"total_amount,omitempty"`
	Status          string             `json:"status" bson:"status,omitempty" binding:"required"`
	CreatedAt       string             `json:"created_at" bson:"created_at,omitempty"`
}

type SalesOrderItem struct {
	ItemID   primitive.ObjectID `json:"item_id" bson:"item_id,omitempty" binding:"required"`
	ItemName string             `json:"item_name" bson:"item_name,omitempty" binding:"required"`
	Price    float64            `json:"price" bson:"price,omitempty" binding:"required"`
	Quantity int                `json:"quantity" bson:"quantity,omitempty" binding:"required,min=1"`
}
