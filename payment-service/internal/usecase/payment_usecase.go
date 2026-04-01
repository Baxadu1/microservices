package usecase

import (
	"context"
	"payment-service/internal/domain"
	"time"
)

type PaymentRepository interface {
	Save(ctx context.Context, payment *domain.Payment) error
	FindByID(ctx context.Context, id string) (*domain.Payment, error)
}

type PaymentUsecase struct {
	repo PaymentRepository
}

func NewPaymentUsecase(r PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: r}
}

func (uc *PaymentUsecase) CreatePayment(ctx context.Context, orderID string, amount int64) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	payment := &domain.Payment{
		ID:            generateID(),
		OrderID:       orderID,
		Amount:        amount,
		Status:        "Authorized",
		TransactionID: generateTxID(),
		CreatedAt:     time.Now(),
	}

	if err := uc.repo.Save(ctx, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

func (uc *PaymentUsecase) GetPayment(ctx context.Context, id string) (*domain.Payment, error) {
	return uc.repo.FindByID(ctx, id)
}
