package repository

import (
	"context"
	"errors"

	"payment-order-api/internal/model"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type UserRepository interface {
	CreateUser(ctx context.Context, user model.User) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (model.User, error)
}

type ProductRepository interface {
	CreateProduct(ctx context.Context, product model.Product) (model.Product, error)
	ListProducts(ctx context.Context) ([]model.Product, error)
	GetProduct(ctx context.Context, id int64) (model.Product, error)
	UpdateProduct(ctx context.Context, product model.Product) (model.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

type OrderRepository interface {
	CreateOrder(ctx context.Context, userID, productID int64, quantity int) (model.Order, error)
	GetOrder(ctx context.Context, id int64) (model.Order, error)
	UpdateOrderStatus(ctx context.Context, id int64, status string) error
}

type PaymentRepository interface {
	CreatePayment(ctx context.Context, orderID, amount int64) (model.Payment, error)
	GetPayment(ctx context.Context, id int64) (model.Payment, error)
	GetPaymentByOrder(ctx context.Context, orderID int64) (model.Payment, error)
	UpdatePaymentStatus(ctx context.Context, id int64, status string) error
}
