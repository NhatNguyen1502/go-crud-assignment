package services

import (
	"errors"

	"go-crud-assignment/internal/models"
	"go-crud-assignment/internal/repositories"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrNameRequired    = errors.New("name is required")
	ErrNameTooShort    = errors.New("name must be at least 3 characters")
	ErrPriceInvalid    = errors.New("price must be greater than 0")
	ErrQuantityInvalid = errors.New("quantity must be greater than or equal to 0")
)

type ProductService struct {
	repo *repositories.ProductRepository
}

func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func validateProduct(name string, price float64, quantity int) error {
	if name == "" {
		return ErrNameRequired
	}
	if len(name) < 3 {
		return ErrNameTooShort
	}
	if price <= 0 {
		return ErrPriceInvalid
	}
	if quantity < 0 {
		return ErrQuantityInvalid
	}
	return nil
}

func (s *ProductService) Create(req models.CreateProductRequest) (*models.Product, error) {
	if err := validateProduct(req.Name, req.Price, req.Quantity); err != nil {
		return nil, err
	}
	return s.repo.Create(req)
}

func (s *ProductService) GetAll(keyword string) ([]models.Product, error) {
	return s.repo.GetAll(keyword)
}

func (s *ProductService) GetByID(id int) (*models.Product, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}

func (s *ProductService) Update(id int, req models.UpdateProductRequest) (*models.Product, error) {
	if err := validateProduct(req.Name, req.Price, req.Quantity); err != nil {
		return nil, err
	}
	product, err := s.repo.Update(id, req)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}

func (s *ProductService) Delete(id int) error {
	deleted, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrProductNotFound
	}
	return nil
}
