package inventory

import (
	"context"
	"errors"
	"strings"
)

// Service defines application use cases for the inventory module.
type Service interface {
	ListStock(ctx context.Context, tenantID string) ([]*Stock, error)
	GetStockByProduct(ctx context.Context, productID string, tenantID string) (*Stock, error)
	RegisterManualMovement(ctx context.Context, tenantID string, req *ManualMovementRequest) (*MovementResponse, error)
	RegisterAutomaticMovement(ctx context.Context, tenantID, productID, movementType string, quantity float64, originID string) (*MovementResponse, error)
	ListMovementsByProduct(ctx context.Context, productID string, tenantID string) ([]*Movement, error)
}

type service struct {
	repo Repository
}

// NewService creates a new inventory Service instance.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListStock(ctx context.Context, tenantID string) ([]*Stock, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	return s.repo.ListStock(ctx, tenantID)
}

func (s *service) GetStockByProduct(ctx context.Context, productID string, tenantID string) (*Stock, error) {
	if productID == "" || tenantID == "" {
		return nil, errors.New("produto_id e tenant_id são obrigatórios")
	}
	return s.repo.GetStockByProduct(ctx, productID, tenantID)
}

func (s *service) RegisterManualMovement(ctx context.Context, tenantID string, req *ManualMovementRequest) (*MovementResponse, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id é obrigatório")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	stock, movement, err := s.repo.RegisterMovementAtomic(
		ctx,
		tenantID,
		req.ProdutoID,
		req.TipoMovimentacao,
		req.Quantidade,
		req.OrigemID,
	)
	if err != nil {
		return nil, err
	}

	return &MovementResponse{
		Stock:    stock,
		Movement: movement,
	}, nil
}

// RegisterAutomaticMovement handles stock updates triggered by other modules (e.g., sale) with an origin ID.
func (s *service) RegisterAutomaticMovement(ctx context.Context, tenantID, productID, movementType string, quantity float64, originID string) (*MovementResponse, error) {
	if tenantID == "" || productID == "" {
		return nil, errors.New("tenant_id e produto_id são obrigatórios")
	}
	movementType = strings.ToUpper(strings.TrimSpace(movementType))
	if !isValidMovementType(movementType) {
		return nil, ErrInvalidMovementType
	}
	if quantity <= 0 {
		return nil, errors.New("quantidade deve ser maior que zero")
	}

	var originPtr *string
	if trimmed := strings.TrimSpace(originID); trimmed != "" {
		originPtr = &trimmed
	}

	stock, movement, err := s.repo.RegisterMovementAtomic(
		ctx,
		tenantID,
		productID,
		movementType,
		quantity,
		originPtr,
	)
	if err != nil {
		return nil, err
	}

	return &MovementResponse{
		Stock:    stock,
		Movement: movement,
	}, nil
}

func (s *service) ListMovementsByProduct(ctx context.Context, productID string, tenantID string) ([]*Movement, error) {
	if productID == "" || tenantID == "" {
		return nil, errors.New("produto_id e tenant_id são obrigatórios")
	}
	return s.repo.ListMovementsByProduct(ctx, productID, tenantID)
}
