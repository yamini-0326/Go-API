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
	config.LoadEnv()
	config.ConnectMongoDB()
	router := g.Default()
	router.GET("/ping", Pong)
	router.POST("/createorder", handlers.CreateSalesOrder)
	router.GET("/orders", handlers.FetchAllSalesOrders)
	router.Run(":8000")

}
