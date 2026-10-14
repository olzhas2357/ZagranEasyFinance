package user

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var allowedRoles = map[string]bool{
	"admin": true, "director": true, "operations_director": true,
	"sales_head": true, "manager": true, "accountant": true, "viewer": true,
	"smm": true, "targetologist": true, "marketer": true, "it_specialist": true, "project_manager": true,
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Login(ctx context.Context, identifier, password string) (*User, error) {
	u, err := s.repo.GetByIdentifier(ctx, strings.TrimSpace(identifier))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !u.IsActive {
		return nil, errors.New("account disabled")
	}
	return u, nil
}

func (s *Service) ListByCompany(ctx context.Context, companyID int) ([]User, error) {
	return s.repo.ListByCompany(ctx, companyID)
}

func (s *Service) CreateCompanyUser(ctx context.Context, companyID int, req CreateRequest) (*User, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	if req.Email == "" || req.FirstName == "" || req.LastName == "" {
		return nil, errors.New("name and email are required")
	}
	if !allowedRoles[req.Role] {
		return nil, errors.New("invalid role")
	}
	if len(req.Password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &User{FirstName: req.FirstName, LastName: req.LastName, Email: &req.Email,
		PasswordHash: string(hash), CompanyID: companyID, Role: req.Role, IsActive: true}
	if err := s.repo.CreateCompanyUser(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) UpdateCompanyUser(ctx context.Context, companyID, id int, req UpdateRequest) error {
	if req.Role != nil && !allowedRoles[*req.Role] {
		return errors.New("invalid role")
	}
	var hash *string
	if req.Password != nil {
		if len(*req.Password) < 8 {
			return errors.New("password must be at least 8 characters")
		}
		value, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		encoded := string(value)
		hash = &encoded
	}
	return s.repo.UpdateCompanyUser(ctx, companyID, id, req, hash)
}

func (s *Service) UpdateCompany(ctx context.Context, companyID int, req CompanyUpdateRequest) error {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 180 {
		return errors.New("company name must contain 2 to 180 characters")
	}
	countryCode := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	baseCurrency := ""
	switch countryCode {
	case "KZ":
		baseCurrency = "KZT"
	case "KG":
		baseCurrency = "KGS"
	default:
		return errors.New("country must be KZ or KG")
	}
	return s.repo.UpdateCompany(ctx, companyID, name, countryCode, baseCurrency)
}

func (s *Service) GetByID(ctx context.Context, id int) (*User, error) {
	return s.repo.GetByID(ctx, id)
}
