package repository

import (
	"context"
	"errors"

	"payment-order-api/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	err := p.pool.QueryRow(ctx, `
INSERT INTO users (name, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, name, email, password_hash, created_at`,
		user.Name, user.Email, user.PasswordHash,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	return user, err
}

func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := p.pool.QueryRow(ctx, `
SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	return user, err
}

func (p *Postgres) CreateProduct(ctx context.Context, product model.Product) (model.Product, error) {
	err := p.pool.QueryRow(ctx, `
INSERT INTO products (name, price, stock)
VALUES ($1, $2, $3)
RETURNING id, name, price, stock, created_at, updated_at`,
		product.Name, product.Price, product.Stock,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt)
	return product, err
}

func (p *Postgres) ListProducts(ctx context.Context) ([]model.Product, error) {
	rows, err := p.pool.Query(ctx, `
SELECT id, name, price, stock, created_at, updated_at FROM products ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := []model.Product{}
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (p *Postgres) GetProduct(ctx context.Context, id int64) (model.Product, error) {
	var product model.Product
	err := p.pool.QueryRow(ctx, `
SELECT id, name, price, stock, created_at, updated_at FROM products WHERE id = $1`, id,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	return product, err
}

func (p *Postgres) UpdateProduct(ctx context.Context, product model.Product) (model.Product, error) {
	err := p.pool.QueryRow(ctx, `
UPDATE products SET name = $2, price = $3, stock = $4, updated_at = NOW()
WHERE id = $1
RETURNING id, name, price, stock, created_at, updated_at`,
		product.ID, product.Name, product.Price, product.Stock,
	).Scan(&product.ID, &product.Name, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	return product, err
}

func (p *Postgres) DeleteProduct(ctx context.Context, id int64) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) CreateOrder(ctx context.Context, userID, productID int64, quantity int) (model.Order, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer tx.Rollback(ctx)

	var price int64
	var stock int
	err = tx.QueryRow(ctx, `SELECT price, stock FROM products WHERE id = $1 FOR UPDATE`, productID).Scan(&price, &stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	if stock < quantity {
		return model.Order{}, ErrInsufficientStock
	}
	if _, err := tx.Exec(ctx, `UPDATE products SET stock = stock - $2, updated_at = NOW() WHERE id = $1`, productID, quantity); err != nil {
		return model.Order{}, err
	}

	order := model.Order{UserID: userID, Total: price * int64(quantity), Status: "PENDING"}
	err = tx.QueryRow(ctx, `
INSERT INTO orders (user_id, total, status)
VALUES ($1, $2, $3)
RETURNING id, user_id, total, status, created_at`,
		order.UserID, order.Total, order.Status,
	).Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt)
	if err != nil {
		return model.Order{}, err
	}
	return order, tx.Commit(ctx)
}

func (p *Postgres) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	var order model.Order
	err := p.pool.QueryRow(ctx, `
SELECT id, user_id, total, status, created_at FROM orders WHERE id = $1`, id,
	).Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	return order, err
}

func (p *Postgres) UpdateOrderStatus(ctx context.Context, id int64, status string) error {
	tag, err := p.pool.Exec(ctx, `UPDATE orders SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) CreatePayment(ctx context.Context, orderID, amount int64) (model.Payment, error) {
	payment := model.Payment{OrderID: orderID, Amount: amount, Status: "QUEUED"}
	err := p.pool.QueryRow(ctx, `
INSERT INTO payments (order_id, amount, status)
VALUES ($1, $2, $3)
RETURNING id, order_id, amount, status, created_at, updated_at`,
		payment.OrderID, payment.Amount, payment.Status,
	).Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	return payment, err
}

func (p *Postgres) GetPayment(ctx context.Context, id int64) (model.Payment, error) {
	var payment model.Payment
	err := p.pool.QueryRow(ctx, `
SELECT id, order_id, amount, status, created_at, updated_at FROM payments WHERE id = $1`, id,
	).Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	return payment, err
}

func (p *Postgres) GetPaymentByOrder(ctx context.Context, orderID int64) (model.Payment, error) {
	var payment model.Payment
	err := p.pool.QueryRow(ctx, `
SELECT id, order_id, amount, status, created_at, updated_at
FROM payments WHERE order_id = $1 ORDER BY id DESC LIMIT 1`, orderID,
	).Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Status, &payment.CreatedAt, &payment.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	return payment, err
}

func (p *Postgres) UpdatePaymentStatus(ctx context.Context, id int64, status string) error {
	tag, err := p.pool.Exec(ctx, `UPDATE payments SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
