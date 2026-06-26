package service

import (
	"context"
	"testing"
	"time"

	"payment-order-api/internal/model"
	"payment-order-api/internal/repository"
)

type fakeRepo struct {
	order         model.Order
	payment       model.Payment
	orderStatus   string
	paymentStatus string
}

func (f *fakeRepo) CreateUser(context.Context, model.User) (model.User, error) {
	return model.User{}, nil
}
func (f *fakeRepo) GetUserByEmail(context.Context, string) (model.User, error) {
	return model.User{}, nil
}
func (f *fakeRepo) CreateProduct(context.Context, model.Product) (model.Product, error) {
	return model.Product{}, nil
}
func (f *fakeRepo) ListProducts(context.Context) ([]model.Product, error) { return nil, nil }
func (f *fakeRepo) GetProduct(context.Context, int64) (model.Product, error) {
	return model.Product{}, nil
}
func (f *fakeRepo) UpdateProduct(context.Context, model.Product) (model.Product, error) {
	return model.Product{}, nil
}
func (f *fakeRepo) DeleteProduct(context.Context, int64) error { return nil }
func (f *fakeRepo) CreateOrder(context.Context, int64, int64, int) (model.Order, error) {
	return f.order, nil
}
func (f *fakeRepo) GetOrder(context.Context, int64) (model.Order, error) { return f.order, nil }
func (f *fakeRepo) UpdateOrderStatus(_ context.Context, _ int64, status string) error {
	f.orderStatus = status
	return nil
}
func (f *fakeRepo) CreatePayment(context.Context, int64, int64) (model.Payment, error) {
	return f.payment, nil
}
func (f *fakeRepo) GetPayment(context.Context, int64) (model.Payment, error) {
	return f.payment, nil
}
func (f *fakeRepo) GetPaymentByOrder(context.Context, int64) (model.Payment, error) {
	return f.payment, nil
}
func (f *fakeRepo) UpdatePaymentStatus(_ context.Context, _ int64, status string) error {
	f.paymentStatus = status
	return nil
}

type fakeQueue struct {
	job model.PaymentJob
}

func (f *fakeQueue) Push(_ context.Context, job model.PaymentJob) error {
	f.job = job
	return nil
}

func TestOrderCreateQueuesPayment(t *testing.T) {
	repo := &fakeRepo{
		order:   model.Order{ID: 105, UserID: 7, Total: 5000, Status: "PENDING", CreatedAt: time.Now()},
		payment: model.Payment{ID: 15, OrderID: 105, Amount: 5000, Status: "QUEUED"},
	}
	queue := &fakeQueue{}
	svc := NewOrderService(repo, repo, queue)

	order, payment, err := svc.Create(context.Background(), 7, model.CreateOrderRequest{ProductID: 1, Quantity: 2})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.Status != "PENDING" || payment.Status != "QUEUED" {
		t.Fatalf("unexpected statuses: order=%s payment=%s", order.Status, payment.Status)
	}
	if queue.job.OrderID != 105 || queue.job.PaymentID != 15 || queue.job.Amount != 5000 {
		t.Fatalf("unexpected queued job: %+v", queue.job)
	}
}

func TestPaymentCompleteSuccess(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewPaymentService(repo, repo, &fakeQueue{})
	err := svc.Complete(context.Background(), model.PaymentJob{PaymentID: 15, OrderID: 105, Amount: 5000}, true)
	if err != nil {
		t.Fatalf("complete payment: %v", err)
	}
	if repo.paymentStatus != "SUCCESS" || repo.orderStatus != "PAID" {
		t.Fatalf("unexpected statuses: payment=%s order=%s", repo.paymentStatus, repo.orderStatus)
	}
}

func TestPaymentCompleteFailed(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewPaymentService(repo, repo, &fakeQueue{})
	err := svc.Complete(context.Background(), model.PaymentJob{PaymentID: 15, OrderID: 105, Amount: 5000}, false)
	if err != nil {
		t.Fatalf("complete payment: %v", err)
	}
	if repo.paymentStatus != "FAILED" || repo.orderStatus != "PAYMENT_FAILED" {
		t.Fatalf("unexpected statuses: payment=%s order=%s", repo.paymentStatus, repo.orderStatus)
	}
}

func TestRepositoryErrorsAreAvailable(t *testing.T) {
	if repository.ErrInsufficientStock == nil || repository.ErrNotFound == nil {
		t.Fatal("expected repository sentinel errors")
	}
}
