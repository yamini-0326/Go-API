package main

import (
	"example/goapi/internal/config"
	"example/goapi/internal/handlers"
	"example/goapi/internal/models"

	g "github.com/gin-gonic/gin"
)

func Pong(c *g.Context) {
	c.IndentedJSON(200, models.Response{
		Message: "Pong",
		Data:    nil,
		Error:   "",
	})
}

func RegisterRoutes(router *g.Engine) {
	router.GET("/ping", Pong)
	router.POST("/createorder", handlers.CreateSalesOrder)
	router.GET("/orders", handlers.FetchAllSalesOrders)
	router.GET("/orders/:id", handlers.FetchSalesOrderById)
	router.PUT("/update_order/:id", handlers.UpdateSalesOrder)
	router.DELETE("/delete_order/:id", handlers.DeleteSalesOrder)
	router.POST("/create_customer", handlers.CreateCustomer)
	router.GET("/customers", handlers.FetchAllCustomers)
	router.GET("/customers/:id", handlers.FetchCustomerById)
	// router.PUT("/update_customer/:id", handlers.UpdateCustomer)
	// router.DELETE("/delete_customer/:id", handlers.DeleteCustomer)
}

func main() {
	// var router *gin.Engine = gin.Default()
	config.LoadEnv()
	config.ConnectMongoDB()
	router := g.Default()
	RegisterRoutes(router)
	router.Run(":8000")

}
