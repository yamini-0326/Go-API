package handlers

import (
	"context"
	"example/goapi/config"
	"example/goapi/models"
	"os"
	"time"

	g "github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var collection = config.GetCollection(config.Client, os.Getenv("COLLECTION_NAME"))

func CreateSalesOrder(c *g.Context) {
	var order models.SalesOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		c.IndentedJSON(400, models.Response{
			Message: "Invalid Request",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	enrichedOrder := enrichOrder(&order)
	enrichedOrder.ID = primitive.NewObjectID()
	_, err := collection.InsertOne(ctx, enrichedOrder)
	if err != nil {
		c.IndentedJSON(500, models.Response{
			Message: "Error creating sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.IndentedJSON(200, models.Response{
		Message: "Sales Order created successfully",
		Data:    map[string]interface{}{"order": enrichedOrder},
		Error:   "",
	})
}

func enrichOrder(order *models.SalesOrder) *models.SalesOrder {
	now := time.Now().Format("2006-01-02T15:04:05")
	order.CreatedAt = now
	order.OrderDate = now
	order.TotalAmount = 0
	for _, item := range order.Items {
		item.Price = item.Price * float64(item.Quantity)
		order.TotalAmount += item.Price
	}
	return order
}

func FetchAllSalesOrders(c *g.Context) {
	var orders []models.SalesOrder
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.IndentedJSON(500, models.Response{
			Message: "Error fetching sales orders",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var order models.SalesOrder
		if err := cursor.Decode(&order); err != nil {
			c.IndentedJSON(500, models.Response{
				Message: "Error decoding sales order",
				Data:    nil,
				Error:   err.Error(),
			})
			return
		}
		orders = append(orders, order)
	}
	c.IndentedJSON(200, models.Response{
		Message: "Sales orders fetched successfully",
		Data:    map[string]interface{}{"orders": orders},
		Error:   "",
	})
}

func FetchSalesOrderById(c *g.Context) {
	id := c.Param("id")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.IndentedJSON(400, models.Response{
			Message: "Invalid ID",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	var order models.SalesOrder
	err = collection.FindOne(ctx, bson.M{"_id": objectId}).Decode(&order)
	if err != nil {
		c.IndentedJSON(500, models.Response{
			Message: "Error fetching sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.IndentedJSON(200, models.Response{
		Message: "Sales order fetched successfully",
		Data:    map[string]interface{}{"order": order},
		Error:   "",
	})
}

func UpdateSalesOrder(c *g.Context) {
	id := c.Param("id")
	var order models.SalesOrder
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := c.ShouldBindJSON(&order); err != nil {
		c.IndentedJSON(400, models.Response{
			Message: "Invalid Request",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.IndentedJSON(400, models.Response{
			Message: "Invalid ID",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	enrichedOrder := enrichOrder(&order)
	_, err = collection.UpdateByID(ctx, objectId, bson.M{"$set": enrichedOrder})
	if err != nil {
		c.IndentedJSON(500, models.Response{
			Message: "Error updating sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.IndentedJSON(200, models.Response{
		Message: "Sales order updated successfully",
		Data:    nil,
		Error:   "",
	})
}

func DeleteSalesOrder(c *g.Context) {
	id := c.Param("id")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.IndentedJSON(400, models.Response{
			Message: "Invalid ID",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	_, err = collection.DeleteOne(ctx, bson.M{"_id": objectId})
	if err != nil {
		c.IndentedJSON(500, models.Response{
			Message: "Error deleting sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.IndentedJSON(200, models.Response{
		Message: "Sales order deleted successfully",
		Data:    nil,
		Error:   "",
	})
}
