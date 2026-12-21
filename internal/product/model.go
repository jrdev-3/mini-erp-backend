package product

import (
	"context"
	"errors"
	"time"
)

// Domain errors for the product module.
var (
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryAlreadyExists = errors.New("category name already in use for this tenant")
	ErrProductNotFound       = errors.New("product not found")
	ErrSKUAlreadyExists      = errors.New("SKU already in use for this tenant")
)

// Category represents a product category within a tenant.
type Category struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Nome         string    `json:"nome"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// Product represents a catalog item within a tenant.
type Product struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	CategoriaID   *string   `json:"categoria_id"`
	CodigoSKU     string    `json:"codigo_sku"`
	Nome          string    `json:"nome"`
	PrecoCusto    float64   `json:"preco_custo"`
	PrecoVenda    float64   `json:"preco_venda"`
	UnidadeMedida string    `json:"unidade_medida"`
	IsActive      bool      `json:"is_active"`
	CriadoEm      time.Time `json:"criado_em"`
	AtualizadoEm  time.Time `json:"atualizado_em"`
}

// ProductFilter holds optional query filters and pagination for listing products.
type ProductFilter struct {
	Nome        string
	CodigoSKU   string
	CategoriaID string
	Page        int
	Limit       int
}

// CategoryRepository defines persistence operations for product categories with tenant isolation.
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id string, tenantID string) (*Category, error)
	GetByName(ctx context.Context, nome string, tenantID string) (*Category, error)
	List(ctx context.Context, tenantID string) ([]*Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id string, tenantID string) error
}

// ProductRepository defines persistence operations for products with tenant isolation.
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string, tenantID string) (*Product, error)
	GetBySKU(ctx context.Context, codigoSKU string, tenantID string) (*Product, error)
	List(ctx context.Context, tenantID string, filter ProductFilter) ([]*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string, tenantID string) error
}
