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

var order_collection = config.GetCollection(config.Client, os.Getenv("ORDER_COLLECTION"))

func CreateSalesOrder(c *g.Context) {
	var order models.SaleOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(400, models.Response{
			Message: "Invalid Request",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := customer_collection.FindOne(ctx, bson.M{"_id": order.CustomerID}).Decode(&models.Customer{})
	if err != nil {
		c.JSON(404, models.Response{
			Message: "Customer id not found",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	err = order_collection.FindOne(ctx, bson.M{"order_number": order.OrderNumber}).Decode(&models.SaleOrder{})
	if err == nil {
		c.JSON(400, models.Response{
			Message: "Order number already exists",
			Data:    nil,
			Error:   "duplicate order number",
		})
		return
	}
	enrichedOrder := enrichOrder(&order)
	enrichedOrder.ID = primitive.NewObjectID()
	_, err = order_collection.InsertOne(ctx, enrichedOrder)
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error creating sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.JSON(200, models.Response{
		Message: "Sales Order created successfully",
		Data:    nil,
		Error:   "",
	})
}

func enrichOrder(order *models.SaleOrder) *models.SaleOrder {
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// cursor, err := order_collection.Find(ctx, bson.M{})
	// if err != nil {
	// 	c.JSON(500, models.Response{
	// 		Message: "Error fetching sales orders",
	// 		Data:    nil,
	// 		Error:   err.Error(),
	// 	})
	// 	return
	// }
	// defer cursor.Close(ctx)
	// for cursor.Next(ctx) {
	// 	var order models.SaleOrder
	// 	if err := cursor.Decode(&order); err != nil {
	// 		c.JSON(500, models.Response{
	// 			Message: "Error decoding sales order",
	// 			Data:    nil,
	// 			Error:   err.Error(),
	// 		})
	// 		return
	// 	}
	// 	orders = append(orders, order)
	// }
	pipeline := bson.A{
		bson.M{
			"$lookup": bson.M{
				"from":         "customer",
				"localField":   "customer_id",
				"foreignField": "_id",
				"as":           "customer",
			},
		},
	}

	cursor, err := order_collection.Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error fetching sales orders",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}

	var results []models.SaleOrderWithCustomer
	if err = cursor.All(ctx, &results); err != nil {
		c.JSON(500, models.Response{
			Message: "Error decoding sales orders",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(200, models.Response{
		Message: "Sales orders fetched successfully",
		Data:    map[string]any{"orders": results},
		Error:   "",
	})
}

func FetchSalesOrderById(c *g.Context) {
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
	pipeline := bson.A{
		bson.M{
			"$match": bson.M{"_id": objectId},
		},
		bson.M{
			"$lookup": bson.M{
				"from":         "customer",
				"localField":   "customer_id",
				"foreignField": "_id",
				"as":           "customer",
			},
		},
	}

	cursor, err := order_collection.Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error fetching sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}

	var results []models.SaleOrderWithCustomer
	if err = cursor.All(ctx, &results); err != nil {
		c.JSON(500, models.Response{
			Message: "Error decoding sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}

	if len(results) == 0 {
		c.JSON(404, models.Response{
			Message: "Sales order not found",
			Data:    nil,
			Error:   "order not found",
		})
		return
	}

	c.JSON(200, models.Response{
		Message: "Sales order fetched successfully",
		Data:    map[string]any{"order": results[0]},
		Error:   "",
	})
}

func UpdateSalesOrder(c *g.Context) {
	id := c.Param("id")
	var order models.SaleOrder
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(400, models.Response{
			Message: "Invalid Request",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, models.Response{
			Message: "Invalid ID",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	enrichedOrder := enrichOrder(&order)

	_, err = order_collection.UpdateByID(ctx, objectId, bson.M{"$set": enrichedOrder})
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error updating sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.JSON(200, models.Response{
		Message: "Sales order updated successfully",
		Data:    nil,
		Error:   "",
	})
}

func DeleteSalesOrder(c *g.Context) {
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
	result, err := order_collection.DeleteOne(ctx, bson.M{"_id": objectId})

	if result.DeletedCount == 0 {
		c.JSON(404, models.Response{
			Message: "Sales order not found",
			Data:    nil,
			Error:   "",
		})
		return
	}
	if err != nil {
		c.JSON(500, models.Response{
			Message: "Error deleting sales order",
			Data:    nil,
			Error:   err.Error(),
		})
		return
	}
	c.JSON(200, models.Response{
		Message: "Sales order deleted successfully",
		Data:    nil,
		Error:   "",
	})
}
