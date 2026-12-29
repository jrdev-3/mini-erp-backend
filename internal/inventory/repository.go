package inventory

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new pgx-backed inventory Repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetStockByProduct(ctx context.Context, productID string, tenantID string) (*Stock, error) {
	query := `
		SELECT id, tenant_id, produto_id, quantidade_atual, quantidade_minima, atualizado_em
		FROM inventory_stock
		WHERE produto_id = $1 AND tenant_id = $2
	`
	var s Stock
	err := r.db.QueryRow(ctx, query, productID, tenantID).Scan(
		&s.ID, &s.TenantID, &s.ProdutoID, &s.QuantidadeAtual, &s.QuantidadeMinima, &s.AtualizadoEm,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStockNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *repository) ListStock(ctx context.Context, tenantID string) ([]*Stock, error) {
	query := `
		SELECT id, tenant_id, produto_id, quantidade_atual, quantidade_minima, atualizado_em
		FROM inventory_stock
		WHERE tenant_id = $1
		ORDER BY atualizado_em DESC
	`
	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*Stock, 0)
	for rows.Next() {
		var s Stock
		if err := rows.Scan(&s.ID, &s.TenantID, &s.ProdutoID, &s.QuantidadeAtual, &s.QuantidadeMinima, &s.AtualizadoEm); err != nil {
			return nil, err
		}
		items = append(items, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *repository) UpdateStock(ctx context.Context, stock *Stock) error {
	query := `
		INSERT INTO inventory_stock (tenant_id, produto_id, quantidade_atual, quantidade_minima)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, produto_id)
		DO UPDATE SET
			quantidade_atual = EXCLUDED.quantidade_atual,
			quantidade_minima = EXCLUDED.quantidade_minima,
			atualizado_em = CURRENT_TIMESTAMP
		RETURNING id, atualizado_em
	`
	return r.db.QueryRow(
		ctx, query,
		stock.TenantID, stock.ProdutoID, stock.QuantidadeAtual, stock.QuantidadeMinima,
	).Scan(&stock.ID, &stock.AtualizadoEm)
}

func (r *repository) AddMovement(ctx context.Context, m *Movement) error {
	query := `
		INSERT INTO inventory_movements (tenant_id, produto_id, tipo_movimentacao, quantidade, origem_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, data_movimentacao
	`
	return r.db.QueryRow(
		ctx, query,
		m.TenantID, m.ProdutoID, m.TipoMovimentacao, m.Quantidade, m.OrigemID,
	).Scan(&m.ID, &m.DataMovimentacao)
}

func (r *repository) ListMovementsByProduct(ctx context.Context, productID string, tenantID string) ([]*Movement, error) {
	query := `
		SELECT id, tenant_id, produto_id, tipo_movimentacao, quantidade, origem_id, data_movimentacao
		FROM inventory_movements
		WHERE produto_id = $1 AND tenant_id = $2
		ORDER BY data_movimentacao DESC
	`
	rows, err := r.db.Query(ctx, query, productID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movements := make([]*Movement, 0)
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.TenantID, &m.ProdutoID, &m.TipoMovimentacao, &m.Quantidade, &m.OrigemID, &m.DataMovimentacao); err != nil {
			return nil, err
		}
		movements = append(movements, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return movements, nil
}

// RegisterMovementAtomic executes stock locking (FOR UPDATE), balance update, and movement logging inside a single transaction.
func (r *repository) RegisterMovementAtomic(
	ctx context.Context,
	tenantID, productID, movementType string,
	quantity float64,
	originID *string,
) (*Stock, *Movement, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	var s Stock
	selectQuery := `
		SELECT id, tenant_id, produto_id, quantidade_atual, quantidade_minima, atualizado_em
		FROM inventory_stock
		WHERE produto_id = $1 AND tenant_id = $2
		FOR UPDATE
	`
	err = tx.QueryRow(ctx, selectQuery, productID, tenantID).Scan(
		&s.ID, &s.TenantID, &s.ProdutoID, &s.QuantidadeAtual, &s.QuantidadeMinima, &s.AtualizadoEm,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			s = Stock{
				TenantID:         tenantID,
				ProdutoID:        productID,
				QuantidadeAtual:  0,
				QuantidadeMinima: 0,
			}
		} else {
			return nil, nil, err
		}
	}

	switch movementType {
	case MovementEntradaCompra, MovementAjusteInventario:
		s.QuantidadeAtual += quantity
	case MovementSaidaVenda, MovementPerda:
		if s.QuantidadeAtual-quantity < 0 {
			return nil, nil, ErrInsufficientStock
		}
		s.QuantidadeAtual -= quantity
	default:
		return nil, nil, ErrInvalidMovementType
	}

	upsertQuery := `
		INSERT INTO inventory_stock (tenant_id, produto_id, quantidade_atual, quantidade_minima)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, produto_id)
		DO UPDATE SET
			quantidade_atual = EXCLUDED.quantidade_atual,
			atualizado_em = CURRENT_TIMESTAMP
		RETURNING id, atualizado_em
	`
	if err := tx.QueryRow(ctx, upsertQuery, s.TenantID, s.ProdutoID, s.QuantidadeAtual, s.QuantidadeMinima).
		Scan(&s.ID, &s.AtualizadoEm); err != nil {
		return nil, nil, err
	}

	m := &Movement{
		TenantID:         tenantID,
		ProdutoID:        productID,
		TipoMovimentacao: movementType,
		Quantidade:       quantity,
		OrigemID:         originID,
	}
	movementQuery := `
		INSERT INTO inventory_movements (tenant_id, produto_id, tipo_movimentacao, quantidade, origem_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, data_movimentacao
	`
	if err := tx.QueryRow(ctx, movementQuery, m.TenantID, m.ProdutoID, m.TipoMovimentacao, m.Quantidade, m.OrigemID).
		Scan(&m.ID, &m.DataMovimentacao); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return &s, m, nil
}
