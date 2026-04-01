package main

import (
	"payment-service/internal/repository"
	paymenthttp "payment-service/internal/transport/http"
	"payment-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	repo := repository.NewPaymentRepository()
	uc := usecase.NewPaymentUsecase(repo)
	handler := paymenthttp.NewPaymentHandler(uc)

	r.POST("/payments", handler.CreatePayment)
	r.GET("/payments/:id", handler.GetPayment)

	r.Run(":8081")
}
