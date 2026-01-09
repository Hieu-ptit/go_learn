package domain

import "context"

// CustomerUseCase defines the business logic interface for customer operations
type CustomerUseCase interface {
	CreateCustomer(ctx context.Context, customer *Customer) error
	GetCustomerByID(ctx context.Context, id int64) (*Customer, error)
	GetAllCustomers(ctx context.Context, filter CustomerFilter) ([]*Customer, error)
	UpdateCustomer(ctx context.Context, customer *Customer) error
	DeleteCustomer(ctx context.Context, id int64) error
}
