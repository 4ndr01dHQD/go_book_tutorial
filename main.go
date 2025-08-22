package main

import (
	"github.com/gin-gonic/gin"
	"gitlab.lesta.group/midi/modules/go-prometheus-api"
	"tutorial/api"
	"tutorial/metrics"
)

func main() {
	prometheus.Init()
	metrics.AddMetrics()

	api.InitDB()
	r := gin.Default()
	r.Use(prometheus.PrometheusMiddleware)
	r.Use(metrics.PrometheusMiddleware)
	r.GET("/metrics", prometheus.PrometheusHandler())
	r.POST("/book", api.CreateBook)
	r.GET("/books", api.GetBooks)
	r.GET("/book/:id", api.GetBook)
	r.PUT("/book/:id", api.UpdateBook)
	r.DELETE("/book/:id", api.DeleteBook)
	r.Run(":8081")
}
