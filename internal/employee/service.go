package employee

import (
	"context"
	"fmt"
	"strings"
)

// Service defines the business logic for employees
type Service interface {
	CreateEmployee(ctx context.Context, userID int, req *CreateEmployeeRequest) (*EmployeeResponse, error)
	GetEmployee(ctx context.Context, userID int, id int) (*EmployeeResponse, error)
	GetEmployees(ctx context.Context, userID int, filter *EmployeeFilter) ([]*EmployeeResponse, error)
	UpdateEmployee(ctx context.Context, userID int, id int, req *UpdateEmployeeRequest) (*EmployeeResponse, error)
	DeleteEmployee(ctx context.Context, userID int, id int) error
}

// service implements Service
type service struct {
	repo Repository
}

// NewService creates a new employee service
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateEmployee creates a new employee
func (s *service) CreateEmployee(ctx context.Context, userID int, req *CreateEmployeeRequest) (*EmployeeResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, fmt.Errorf("employee name is required")
	}

	if req.Role == "" {
		req.Role = RoleStaff
	}
	if req.Status == "" {
		req.Status = StatusActive
	}

	employee, err := s.repo.CreateEmployee(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return NewEmployeeResponse(employee), nil
}

// GetEmployee retrieves an employee by ID
func (s *service) GetEmployee(ctx context.Context, userID int, id int) (*EmployeeResponse, error) {
	employee, err := s.repo.GetEmployeeByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewEmployeeResponse(employee), nil
}

// GetEmployees retrieves all employees for a user
func (s *service) GetEmployees(ctx context.Context, userID int, filter *EmployeeFilter) ([]*EmployeeResponse, error) {
	if filter == nil {
		filter = &EmployeeFilter{Limit: 100, Offset: 0}
	}

	employees, err := s.repo.GetEmployees(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*EmployeeResponse
	for _, employee := range employees {
		responses = append(responses, NewEmployeeResponse(employee))
	}

	return responses, nil
}

// UpdateEmployee updates an existing employee
func (s *service) UpdateEmployee(ctx context.Context, userID int, id int, req *UpdateEmployeeRequest) (*EmployeeResponse, error) {
	_, err := s.repo.GetEmployeeByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	employee, err := s.repo.UpdateEmployee(ctx, id, userID, req)
	if err != nil {
		return nil, err
	}

	return NewEmployeeResponse(employee), nil
}

// DeleteEmployee deletes an employee
func (s *service) DeleteEmployee(ctx context.Context, userID int, id int) error {
	return s.repo.DeleteEmployee(ctx, id, userID)
}
