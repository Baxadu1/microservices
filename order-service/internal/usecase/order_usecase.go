package usecase

import (
	"context"
	"fmt"
	"order-service/internal/domain"
	"time"
)

type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id string, status string) error
}

type PaymentClient interface {
	AuthorizePayment(ctx context.Context, orderID string, amount int64) (string, string, error)
}

type OrderUsecase struct {
	repo   OrderRepository
	client PaymentClient
}

func NewOrderUsecase(r OrderRepository, c PaymentClient) *OrderUsecase {
	return &OrderUsecase{repo: r, client: c}
}

func (uc *OrderUsecase) CreateOrder(ctx context.Context, customerID, itemName string, amount int64) (*domain.Order, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	order := &domain.Order{
		ID:         generateID(),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     "Pending",
		CreatedAt:  time.Now(),
	}

	if err := uc.repo.Save(ctx, order); err != nil {
		return nil, err
	}

	_, status, err := uc.client.AuthorizePayment(ctx, order.ID, order.Amount)
	if err != nil {
		uc.repo.UpdateStatus(ctx, order.ID, "Failed")
		return order, err
	}

	uc.repo.UpdateStatus(ctx, order.ID, status)
	return order, nil
}

func (uc *OrderUsecase) GetOrderByID(ctx context.Context, id string) (*domain.Order, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *OrderUsecase) CancelOrder(ctx context.Context, id string) error {
	order, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if order.Status != "Pending" {
		return fmt.Errorf("cannot cancel order with status %s", order.Status)
	}
	return uc.repo.UpdateStatus(ctx, id, "Cancelled")
}
