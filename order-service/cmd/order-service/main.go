package main

import (
	"net/http"
	"time"

	"order-service/internal/repository"
	orderhttp "order-service/internal/transport/http"
	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	client := &http.Client{Timeout: 2 * time.Second}

	repo := repository.NewOrderRepository()

	paymentClient := orderhttp.NewPaymentClient(client, "http://localhost:8081")

	uc := usecase.NewOrderUsecase(repo, paymentClient)

	handler := orderhttp.NewOrderHandler(uc)

	r.POST("/orders", handler.CreateOrder)
	r.GET("/orders/:id", handler.GetOrder)
	r.PATCH("/orders/:id/cancel", handler.CancelOrder)

	r.Run(":8080")
}
