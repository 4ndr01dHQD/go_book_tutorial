package main

import (
	"github.com/gin-gonic/gin"
	"tutorial/api"
	"tutorial/metrics"
)

func main() {
	metrics.Init()

	api.InitDB()
	r := gin.Default()
	r.Use(metrics.PrometheusMiddleware)
	r.GET("/metrics", metrics.PrometheusHandler())
	r.POST("/book", api.CreateBook)
	r.GET("/books", api.GetBooks)
	r.GET("/book/:id", api.GetBook)
	r.PUT("/book/:id", api.UpdateBook)
	r.DELETE("/book/:id", api.DeleteBook)
	r.Run(":8081")
}
