package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SaleOrder struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber string             `json:"order_number" bson:"order_number,omitempty" binding:"required"`
	OrderDate   string             `json:"order_date" bson:"order_date,omitempty"`
	CustomerID  primitive.ObjectID `json:"customer_id" bson:"customer_id,omitempty" binding:"required"`
	Items       []SaleOrderItem    `json:"items" bson:"items" binding:"required,min=1,dive"`
	TotalAmount float64            `json:"total_amount" bson:"total_amount,omitempty"`
	Status      string             `json:"status" bson:"status,omitempty" binding:"required"`
	CreatedAt   string             `json:"created_at" bson:"created_at,omitempty"`
}

type SaleOrderItem struct {
	ItemID   primitive.ObjectID `json:"item_id" bson:"item_id,omitempty" binding:"required"`
	ItemName string             `json:"item_name" bson:"item_name,omitempty" binding:"required"`
	Price    float64            `json:"price" bson:"price,omitempty" binding:"required"`
	Quantity int                `json:"quantity" bson:"quantity,omitempty" binding:"required,min=1"`
}

type SaleOrderWithCustomer struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber string             `json:"order_number" bson:"order_number,omitempty"`
	OrderDate   string             `json:"order_date" bson:"order_date,omitempty"`
	CustomerID  primitive.ObjectID `json:"-" bson:"customer_id,omitempty"`
	Items       []SaleOrderItem    `json:"items" bson:"items"`
	TotalAmount float64            `json:"total_amount" bson:"total_amount,omitempty"`
	Status      string             `json:"status" bson:"status,omitempty"`
	CreatedAt   string             `json:"created_at" bson:"created_at,omitempty"`
	Customer    []Customer         `json:"customer" bson:"customer,omitempty"`
}
