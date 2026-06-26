package service

import (
	"context"

	"payment-order-api/internal/model"
	"payment-order-api/internal/payment"
	"payment-order-api/internal/repository"
)

type PaymentService struct {
	orders   repository.OrderRepository
	payments repository.PaymentRepository
	queue    payment.Pusher
}

func NewPaymentService(orders repository.OrderRepository, payments repository.PaymentRepository, queue payment.Pusher) *PaymentService {
	return &PaymentService{orders: orders, payments: payments, queue: queue}
}

func (s *PaymentService) Create(ctx context.Context, orderID int64) (model.Payment, error) {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return model.Payment{}, err
	}
	pmt, err := s.payments.CreatePayment(ctx, order.ID, order.Total)
	if err != nil {
		return model.Payment{}, err
	}
	err = s.queue.Push(ctx, model.PaymentJob{PaymentID: pmt.ID, OrderID: order.ID, Amount: pmt.Amount})
	return pmt, err
}

func (s *PaymentService) Get(ctx context.Context, id int64) (model.Payment, error) {
	return s.payments.GetPayment(ctx, id)
}

func (s *PaymentService) Complete(ctx context.Context, job model.PaymentJob, success bool) error {
	if success {
		if err := s.payments.UpdatePaymentStatus(ctx, job.PaymentID, "SUCCESS"); err != nil {
			return err
		}
		return s.orders.UpdateOrderStatus(ctx, job.OrderID, "PAID")
	}
	if err := s.payments.UpdatePaymentStatus(ctx, job.PaymentID, "FAILED"); err != nil {
		return err
	}
	return s.orders.UpdateOrderStatus(ctx, job.OrderID, "PAYMENT_FAILED")
}
