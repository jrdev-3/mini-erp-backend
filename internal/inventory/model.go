package inventory

import (
	"context"
	"errors"
	"time"
)

// Movement type constants matching the database schema.
const (
	MovementEntradaCompra    = "ENTRADA_COMPRA"
	MovementSaidaVenda       = "SAIDA_VENDA"
	MovementAjusteInventario = "AJUSTE_INVENTARIO"
	MovementPerda            = "PERDA"
)

// Domain errors for the inventory module.
var (
	ErrStockNotFound       = errors.New("stock record not found")
	ErrInsufficientStock   = errors.New("insufficient stock for this operation")
	ErrInvalidMovementType = errors.New("invalid movement type")
)

// Stock represents the current physical stock balance of a product within a tenant.
type Stock struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	ProdutoID        string    `json:"produto_id"`
	QuantidadeAtual  float64   `json:"quantidade_atual"`
	QuantidadeMinima float64   `json:"quantidade_minima"`
	AtualizadoEm     time.Time `json:"atualizado_em"`
}

// Movement represents a historical stock movement log entry within a tenant.
type Movement struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	ProdutoID        string    `json:"produto_id"`
	TipoMovimentacao string    `json:"tipo_movimentacao"`
	Quantidade       float64   `json:"quantidade"`
	OrigemID         *string   `json:"origem_id"`
	DataMovimentacao time.Time `json:"data_movimentacao"`
}

// Repository defines persistence operations for stock and movements with tenant isolation.
type Repository interface {
	GetStockByProduct(ctx context.Context, productID string, tenantID string) (*Stock, error)
	ListStock(ctx context.Context, tenantID string) ([]*Stock, error)
	UpdateStock(ctx context.Context, stock *Stock) error
	AddMovement(ctx context.Context, m *Movement) error
	ListMovementsByProduct(ctx context.Context, productID string, tenantID string) ([]*Movement, error)
	RegisterMovementAtomic(ctx context.Context, tenantID, productID, movementType string, quantity float64, originID *string) (*Stock, *Movement, error)
}
