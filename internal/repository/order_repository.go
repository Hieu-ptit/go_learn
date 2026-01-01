package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"order-service-go/internal/model"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *model.Order) (*model.Order, error) {
	query := `
		INSERT INTO orders (customer_name, customer_email, shipping_address, total_amount, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		order.CustomerName,
		order.CustomerEmail,
		order.ShippingAddress,
		order.TotalAmount,
		order.Status,
	).Scan(&order.ID, &order.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("error creating order: %w", err)
	}

	return order, nil
}

func (r *OrderRepository) GetByID(id int64) (*model.Order, error) {
	query := `
		SELECT id, customer_name, customer_email, shipping_address, total_amount, status, created_at
		FROM orders
		WHERE id = $1
	`

	order := &model.Order{}
	err := r.db.QueryRow(query, id).Scan(
		&order.ID,
		&order.CustomerName,
		&order.CustomerEmail,
		&order.ShippingAddress,
		&order.TotalAmount,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("order not found")
		}
		return nil, fmt.Errorf("error getting order: %w", err)
	}

	return order, nil
}
