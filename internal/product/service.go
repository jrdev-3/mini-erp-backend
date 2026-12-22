package product

import (
	"context"
	"errors"
)

// Service defines application use cases for the product and category module.
type Service interface {
	CreateCategory(ctx context.Context, tenantID string, req *CategoryRequest) (*Category, error)
	ListCategories(ctx context.Context, tenantID string) ([]*Category, error)
	CreateProduct(ctx context.Context, tenantID string, req *ProductRequest) (*Product, error)
	GetProductByID(ctx context.Context, id string, tenantID string) (*Product, error)
	ListProducts(ctx context.Context, tenantID string, filter ProductFilter) ([]*Product, error)
	UpdateProduct(ctx context.Context, id string, tenantID string, req *ProductRequest) (*Product, error)
	DeleteProduct(ctx context.Context, id string, tenantID string) error
}

type service struct {
	categoryRepo CategoryRepository
	productRepo  ProductRepository
}

// NewService creates a new product Service instance.
func NewService(categoryRepo CategoryRepository, productRepo ProductRepository) Service {
	return &service{
		categoryRepo: categoryRepo,
		productRepo:  productRepo,
	}
}

func (s *service) CreateCategory(ctx context.Context, tenantID string, req *CategoryRequest) (*Category, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.categoryRepo.GetByName(ctx, req.Nome, tenantID)
	if err == nil && existing != nil {
		return nil, ErrCategoryAlreadyExists
	}
	if err != nil && !errors.Is(err, ErrCategoryNotFound) {
		return nil, err
	}

	category := &Category{
		TenantID: tenantID,
		Nome:     req.Nome,
	}
	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *service) ListCategories(ctx context.Context, tenantID string) ([]*Category, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	return s.categoryRepo.List(ctx, tenantID)
}

func (s *service) CreateProduct(ctx context.Context, tenantID string, req *ProductRequest) (*Product, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if err := s.ensureUniqueSKU(ctx, req.CodigoSKU, tenantID); err != nil {
		return nil, err
	}

	if err := s.ensureCategoryExists(ctx, req.CategoriaID, tenantID); err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	p := &Product{
		TenantID:      tenantID,
		CategoriaID:   req.CategoriaID,
		CodigoSKU:     req.CodigoSKU,
		Nome:          req.Nome,
		PrecoCusto:    req.PrecoCusto,
		PrecoVenda:    req.PrecoVenda,
		UnidadeMedida: req.UnidadeMedida,
		IsActive:      isActive,
	}
	if err := s.productRepo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) GetProductByID(ctx context.Context, id string, tenantID string) (*Product, error) {
	if id == "" || tenantID == "" {
		return nil, errors.New("id do produto e tenant_id são obrigatórios")
	}
	return s.productRepo.GetByID(ctx, id, tenantID)
}

func (s *service) ListProducts(ctx context.Context, tenantID string, filter ProductFilter) ([]*Product, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	return s.productRepo.List(ctx, tenantID, filter)
}

func (s *service) UpdateProduct(ctx context.Context, id string, tenantID string, req *ProductRequest) (*Product, error) {
	if id == "" || tenantID == "" {
		return nil, errors.New("id do produto e tenant_id são obrigatórios")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.productRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if existing.CodigoSKU != req.CodigoSKU {
		if err := s.ensureUniqueSKU(ctx, req.CodigoSKU, tenantID); err != nil {
			return nil, err
		}
	}

	if err := s.ensureCategoryExists(ctx, req.CategoriaID, tenantID); err != nil {
		return nil, err
	}

	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	existing.CategoriaID = req.CategoriaID
	existing.CodigoSKU = req.CodigoSKU
	existing.Nome = req.Nome
	existing.PrecoCusto = req.PrecoCusto
	existing.PrecoVenda = req.PrecoVenda
	existing.UnidadeMedida = req.UnidadeMedida
	existing.IsActive = isActive

	if err := s.productRepo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *service) DeleteProduct(ctx context.Context, id string, tenantID string) error {
	if id == "" || tenantID == "" {
		return errors.New("id do produto e tenant_id são obrigatórios")
	}
	return s.productRepo.Delete(ctx, id, tenantID)
}

func (s *service) ensureUniqueSKU(ctx context.Context, sku string, tenantID string) error {
	existing, err := s.productRepo.GetBySKU(ctx, sku, tenantID)
	if err == nil && existing != nil {
		return ErrSKUAlreadyExists
	}
	if err != nil && !errors.Is(err, ErrProductNotFound) {
		return err
	}
	return nil
}

func (s *service) ensureCategoryExists(ctx context.Context, categoryID *string, tenantID string) error {
	if categoryID == nil {
		return nil
	}
	_, err := s.categoryRepo.GetByID(ctx, *categoryID, tenantID)
	return err
}
