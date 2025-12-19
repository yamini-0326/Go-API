package main

import (
	"example/goapi/config"
	"example/goapi/handlers"
	"example/goapi/models"

	g "github.com/gin-gonic/gin"
)

func Pong(c *g.Context) {
	c.IndentedJSON(200, models.Response{
		Message: "Pong",
		Data:    nil,
		Error:   "",
	})
}
func main() {
	// var router *gin.Engine = gin.Default()
	config.LoadEnv()
	config.ConnectMongoDB()
	router := g.Default()
	router.GET("/ping", Pong)
	router.POST("/createorder", handlers.CreateSalesOrder)
	router.GET("/orders", handlers.FetchAllSalesOrders)
	router.GET("/orders/:id", handlers.FetchSalesOrderById)
	router.PUT("/update_order/:id", handlers.UpdateSalesOrder)
	router.DELETE("/delete_order/:id", handlers.DeleteSalesOrder)
	router.Run(":8000")

}
