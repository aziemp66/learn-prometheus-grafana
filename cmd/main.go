package main

import (
	"log"
	"payment-service/api"
	"payment-service/api/middleware"
	"payment-service/repository"
	"payment-service/service"
	"payment-service/telemetry"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Initialize Prometheus Metrics
	telemetry.Init()

	// Initialize Dependencies
	repo := repository.NewPaymentRepository()
	svc := service.NewPaymentService(repo)
	handler := api.NewPaymentHandler(svc)

	// Setup Router
	r := gin.New()
	r.Use(gin.Recovery()) // Basic recovery from panics

	r.Use(middleware.PrometheusMiddleware())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Define Routes
	v1 := r.Group("/api/v1")
	{
		v1.POST("/process", handler.ProcessPayment)
		v1.GET("/status/:id", handler.GetStatus)
	}

	log.Println("Starting Payment Service on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
