package domain

import (
	"errors"
	"time"
)

type Customer struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CustomerFilter struct {
	Page  int
	Limit int
}

var (
	ErrInvalidCustomerName  = errors.New("customer name is required")
	ErrInvalidCustomerEmail = errors.New("customer email is required and must be valid")
	ErrCustomerNotFound     = errors.New("customer not found")
	ErrEmailAlreadyExists   = errors.New("email already exists")
)

// Validate validates customer data
func (c *Customer) Validate() error {
	if c.Name == "" {
		return ErrInvalidCustomerName
	}
	if c.Email == "" {
		return ErrInvalidCustomerEmail
	}
	return nil
}
