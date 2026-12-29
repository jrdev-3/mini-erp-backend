package inventory

import (
	"errors"
	"strings"
)

// ManualMovementRequest represents the payload to register a stock movement.
type ManualMovementRequest struct {
	ProdutoID        string  `json:"produto_id"`
	TipoMovimentacao string  `json:"tipo_movimentacao"`
	Quantidade       float64 `json:"quantidade"`
	OrigemID         *string `json:"origem_id"`
}

// MovementResponse returns the updated stock balance alongside the recorded movement log.
type MovementResponse struct {
	Stock    *Stock    `json:"stock"`
	Movement *Movement `json:"movement"`
}

// Validate checks and normalizes ManualMovementRequest fields.
func (r *ManualMovementRequest) Validate() error {
	r.ProdutoID = strings.TrimSpace(r.ProdutoID)
	if r.ProdutoID == "" {
		return errors.New("produto_id é obrigatório")
	}

	r.TipoMovimentacao = strings.ToUpper(strings.TrimSpace(r.TipoMovimentacao))
	if !isValidMovementType(r.TipoMovimentacao) {
		return ErrInvalidMovementType
	}

	if r.Quantidade <= 0 {
		return errors.New("quantidade deve ser maior que zero")
	}

	if r.OrigemID != nil {
		trimmed := strings.TrimSpace(*r.OrigemID)
		if trimmed == "" {
			r.OrigemID = nil
		} else {
			r.OrigemID = &trimmed
		}
	}

	return nil
}

func isValidMovementType(movementType string) bool {
	switch movementType {
	case MovementEntradaCompra, MovementSaidaVenda, MovementAjusteInventario, MovementPerda:
		return true
	default:
		return false
	}
}
