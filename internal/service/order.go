package service

import (
	"context"

	"payment-order-api/internal/model"
	"payment-order-api/internal/payment"
	"payment-order-api/internal/repository"
)

type OrderService struct {
	orders   repository.OrderRepository
	payments repository.PaymentRepository
	queue    payment.Pusher
}

func NewOrderService(orders repository.OrderRepository, payments repository.PaymentRepository, queue payment.Pusher) *OrderService {
	return &OrderService{orders: orders, payments: payments, queue: queue}
}

func (s *OrderService) Create(ctx context.Context, userID int64, req model.CreateOrderRequest) (model.Order, model.Payment, error) {
	order, err := s.orders.CreateOrder(ctx, userID, req.ProductID, req.Quantity)
	if err != nil {
		return model.Order{}, model.Payment{}, err
	}
	pmt, err := s.payments.CreatePayment(ctx, order.ID, order.Total)
	if err != nil {
		return model.Order{}, model.Payment{}, err
	}
	err = s.queue.Push(ctx, model.PaymentJob{PaymentID: pmt.ID, OrderID: order.ID, Amount: order.Total})
	return order, pmt, err
}

func (s *OrderService) Get(ctx context.Context, id int64) (model.Order, error) {
	return s.orders.GetOrder(ctx, id)
}
