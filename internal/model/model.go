package model

import "time"

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Product struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" binding:"required"`
	Price     int64     `json:"price" binding:"required,min=1"`
	Stock     int       `json:"stock" binding:"required,min=0"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type Order struct {
	ID        int64     `json:"order_id"`
	UserID    int64     `json:"user_id,omitempty"`
	Total     int64     `json:"total"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Payment struct {
	ID        int64     `json:"payment_id"`
	OrderID   int64     `json:"order_id"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type CreateOrderRequest struct {
	ProductID int64 `json:"product_id" binding:"required,min=1"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}

type CreatePaymentRequest struct {
	OrderID int64 `json:"order_id" binding:"required,min=1"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type PaymentJob struct {
	PaymentID int64 `json:"payment_id"`
	OrderID   int64 `json:"order_id"`
	Amount    int64 `json:"amount"`
}
