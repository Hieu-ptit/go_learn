package usecase

import (
	"context"
	"order-service-go/internal/domain"
	"time"
)

// customerUseCase implements the CustomerUseCase interface
type customerUseCase struct {
	customerRepo   domain.CustomerRepository
	contextTimeout time.Duration
}

// NewCustomerUseCase creates a new customer use case
func NewCustomerUseCase(repo domain.CustomerRepository, timeout time.Duration) domain.CustomerUseCase {
	return &customerUseCase{
		customerRepo:   repo,
		contextTimeout: timeout,
	}
}

// CreateCustomer creates a new customer
func (uc *customerUseCase) CreateCustomer(ctx context.Context, customer *domain.Customer) error {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	// Validate customer data
	if err := customer.Validate(); err != nil {
		return err
	}

	// Check if email already exists
	existingCustomer, err := uc.customerRepo.GetByEmail(ctx, customer.Email)
	if err == nil && existingCustomer != nil {
		return domain.ErrEmailAlreadyExists
	}

	// Set timestamps
	now := time.Now()
	customer.CreatedAt = now
	customer.UpdatedAt = now

	// Create customer
	return uc.customerRepo.Create(ctx, customer)
}

// GetCustomerByID retrieves a customer by ID
func (uc *customerUseCase) GetCustomerByID(ctx context.Context, id int64) (*domain.Customer, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	customer, err := uc.customerRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if customer == nil {
		return nil, domain.ErrCustomerNotFound
	}

	return customer, nil
}

// GetAllCustomers retrieves all customers with pagination
func (uc *customerUseCase) GetAllCustomers(ctx context.Context, filter domain.CustomerFilter) ([]*domain.Customer, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	// Set default pagination
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	return uc.customerRepo.GetAll(ctx, filter)
}

// UpdateCustomer updates an existing customer
func (uc *customerUseCase) UpdateCustomer(ctx context.Context, customer *domain.Customer) error {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	// Validate customer data
	if err := customer.Validate(); err != nil {
		return err
	}

	// Check if customer exists
	existingCustomer, err := uc.customerRepo.GetByID(ctx, customer.ID)
	if err != nil {
		return err
	}
	if existingCustomer == nil {
		return domain.ErrCustomerNotFound
	}

	// Check if email is being changed and already exists
	if existingCustomer.Email != customer.Email {
		emailCustomer, err := uc.customerRepo.GetByEmail(ctx, customer.Email)
		if err == nil && emailCustomer != nil && emailCustomer.ID != customer.ID {
			return domain.ErrEmailAlreadyExists
		}
	}

	// Update timestamp
	customer.UpdatedAt = time.Now()
	customer.CreatedAt = existingCustomer.CreatedAt

	return uc.customerRepo.Update(ctx, customer)
}

// DeleteCustomer deletes a customer
func (uc *customerUseCase) DeleteCustomer(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	// Check if customer exists
	customer, err := uc.customerRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if customer == nil {
		return domain.ErrCustomerNotFound
	}

	return uc.customerRepo.Delete(ctx, id)
}
