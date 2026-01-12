package handlers

import (
	"context"
	"example/goapi/internal/config"
	"example/goapi/internal/models"
	"os"
	"time"

	g "github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var customer_collection = config.GetCollection(config.Client, os.Getenv("CUSTOMER_COLLECTION"))

func CreateCustomer(c *g.Context) {
	var customer models.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(400, models.Response{
			Message: "Invalid Request",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	customer.ID = primitive.NewObjectID()
	_, err := customer_collection.InsertOne(ctx, customer)
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error creating customer",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(200, models.Response{
		Message: "Customers created successfully",
		Data:    nil,
		Error:   "",
	})

}

func FetchAllCustomers(c *g.Context) {
	var customers []models.Customer
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cursor, err := customer_collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error fetching customers",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var customer models.Customer
		if err := cursor.Decode(&customer); err != nil {
			c.JSON(500, models.Response{
				Message: "Error decoding customer",
				Data:    nil,
				Error:   err.Error(),
			})
			return
		}
		customers = append(customers, customer)
	}
	c.JSON(200, models.Response{
		Message: "Customers fetched successfully",
		Data:    map[string]any{"customers": customers},
		Error:   "",
	})
}

func FetchCustomerById(c *g.Context) {
	id := c.Param("id")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, models.Response{
			Message: "Invalid ID",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	var customer models.Customer
	err = customer_collection.FindOne(ctx, bson.M{"_id": objectId}).Decode(&customer)
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error fetching customer",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.JSON(200, models.Response{
		Message: "Customer fetched successfully",
		Data:    map[string]any{"customer": customer},
		Error:   "",
	})
}
