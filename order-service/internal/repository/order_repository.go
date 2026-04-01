package repository

import (
    "context"
    "order-service/internal/domain"
)

type OrderRepository struct {
    storage map[string]*domain.Order
}

func NewOrderRepository() *OrderRepository {
    return &OrderRepository{storage: make(map[string]*domain.Order)}
}

func (r *OrderRepository) Save(ctx context.Context, order *domain.Order) error {
    r.storage[order.ID] = order
    return nil
}

func (r *OrderRepository) FindByID(ctx context.Context, id string) (*domain.Order, error) {
    return r.storage[id], nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id string, status string) error {
    if order, ok := r.storage[id]; ok {
        order.Status = status
    }
    return nil
}
