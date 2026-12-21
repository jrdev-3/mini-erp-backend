package product

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type categoryRepository struct {
	db *pgxpool.Pool
}

// NewCategoryRepository creates a new pgx-backed CategoryRepository.
func NewCategoryRepository(db *pgxpool.Pool) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, category *Category) error {
	query := `
		INSERT INTO product_categories (tenant_id, nome)
		VALUES ($1, $2)
		RETURNING id, criado_em, atualizado_em
	`
	return r.db.QueryRow(ctx, query, category.TenantID, category.Nome).
		Scan(&category.ID, &category.CriadoEm, &category.AtualizadoEm)
}

func (r *categoryRepository) GetByID(ctx context.Context, id string, tenantID string) (*Category, error) {
	query := `
		SELECT id, tenant_id, nome, criado_em, atualizado_em
		FROM product_categories
		WHERE id = $1 AND tenant_id = $2
	`
	var c Category
	err := r.db.QueryRow(ctx, query, id, tenantID).
		Scan(&c.ID, &c.TenantID, &c.Nome, &c.CriadoEm, &c.AtualizadoEm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepository) GetByName(ctx context.Context, nome string, tenantID string) (*Category, error) {
	query := `
		SELECT id, tenant_id, nome, criado_em, atualizado_em
		FROM product_categories
		WHERE LOWER(nome) = LOWER($1) AND tenant_id = $2
	`
	var c Category
	err := r.db.QueryRow(ctx, query, nome, tenantID).
		Scan(&c.ID, &c.TenantID, &c.Nome, &c.CriadoEm, &c.AtualizadoEm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepository) List(ctx context.Context, tenantID string) ([]*Category, error) {
	query := `
		SELECT id, tenant_id, nome, criado_em, atualizado_em
		FROM product_categories
		WHERE tenant_id = $1
		ORDER BY nome ASC
	`
	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]*Category, 0)
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Nome, &c.CriadoEm, &c.AtualizadoEm); err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *categoryRepository) Update(ctx context.Context, category *Category) error {
	query := `
		UPDATE product_categories
		SET nome = $1, atualizado_em = CURRENT_TIMESTAMP
		WHERE id = $2 AND tenant_id = $3
		RETURNING atualizado_em
	`
	err := r.db.QueryRow(ctx, query, category.Nome, category.ID, category.TenantID).
		Scan(&category.AtualizadoEm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCategoryNotFound
		}
		return err
	}
	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, id string, tenantID string) error {
	query := `
		DELETE FROM product_categories
		WHERE id = $1 AND tenant_id = $2
	`
	tag, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

type productRepository struct {
	db *pgxpool.Pool
}

// NewProductRepository creates a new pgx-backed ProductRepository.
func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, product *Product) error {
	query := `
		INSERT INTO products (
			tenant_id, categoria_id, codigo_sku, nome,
			preco_custo, preco_venda, unidade_medida, is_active
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, criado_em, atualizado_em
	`
	return r.db.QueryRow(
		ctx, query,
		product.TenantID, product.CategoriaID, product.CodigoSKU, product.Nome,
		product.PrecoCusto, product.PrecoVenda, product.UnidadeMedida, product.IsActive,
	).Scan(&product.ID, &product.CriadoEm, &product.AtualizadoEm)
}

func (r *productRepository) GetByID(ctx context.Context, id string, tenantID string) (*Product, error) {
	query := `
		SELECT id, tenant_id, categoria_id, codigo_sku, nome,
		       preco_custo, preco_venda, unidade_medida, is_active, criado_em, atualizado_em
		FROM products
		WHERE id = $1 AND tenant_id = $2
	`
	return r.scanOne(ctx, query, id, tenantID)
}

func (r *productRepository) GetBySKU(ctx context.Context, codigoSKU string, tenantID string) (*Product, error) {
	query := `
		SELECT id, tenant_id, categoria_id, codigo_sku, nome,
		       preco_custo, preco_venda, unidade_medida, is_active, criado_em, atualizado_em
		FROM products
		WHERE codigo_sku = $1 AND tenant_id = $2
	`
	return r.scanOne(ctx, query, codigoSKU, tenantID)
}

func (r *productRepository) scanOne(ctx context.Context, query string, arg1 string, tenantID string) (*Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, query, arg1, tenantID).Scan(
		&p.ID, &p.TenantID, &p.CategoriaID, &p.CodigoSKU, &p.Nome,
		&p.PrecoCusto, &p.PrecoVenda, &p.UnidadeMedida, &p.IsActive, &p.CriadoEm, &p.AtualizadoEm,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *productRepository) List(ctx context.Context, tenantID string, filter ProductFilter) ([]*Product, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT id, tenant_id, categoria_id, codigo_sku, nome,
		       preco_custo, preco_venda, unidade_medida, is_active, criado_em, atualizado_em
		FROM products
		WHERE tenant_id = $1 AND is_active = TRUE
	`)

	args := []any{tenantID}
	argIdx := 2

	if filter.Nome != "" {
		sb.WriteString(fmt.Sprintf(" AND nome ILIKE $%d", argIdx))
		args = append(args, "%"+filter.Nome+"%")
		argIdx++
	}
	if filter.CodigoSKU != "" {
		sb.WriteString(fmt.Sprintf(" AND codigo_sku = $%d", argIdx))
		args = append(args, strings.ToUpper(strings.TrimSpace(filter.CodigoSKU)))
		argIdx++
	}
	if filter.CategoriaID != "" {
		sb.WriteString(fmt.Sprintf(" AND categoria_id = $%d", argIdx))
		args = append(args, filter.CategoriaID)
		argIdx++
	}

	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	sb.WriteString(fmt.Sprintf(" ORDER BY nome ASC LIMIT $%d OFFSET $%d", argIdx, argIdx+1))
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]*Product, 0)
	for rows.Next() {
		var p Product
		err := rows.Scan(
			&p.ID, &p.TenantID, &p.CategoriaID, &p.CodigoSKU, &p.Nome,
			&p.PrecoCusto, &p.PrecoVenda, &p.UnidadeMedida, &p.IsActive, &p.CriadoEm, &p.AtualizadoEm,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func (r *productRepository) Update(ctx context.Context, product *Product) error {
	query := `
		UPDATE products
		SET categoria_id = $1, codigo_sku = $2, nome = $3,
		    preco_custo = $4, preco_venda = $5, unidade_medida = $6,
		    is_active = $7, atualizado_em = CURRENT_TIMESTAMP
		WHERE id = $8 AND tenant_id = $9
		RETURNING atualizado_em
	`
	err := r.db.QueryRow(
		ctx, query,
		product.CategoriaID, product.CodigoSKU, product.Nome,
		product.PrecoCusto, product.PrecoVenda, product.UnidadeMedida,
		product.IsActive, product.ID, product.TenantID,
	).Scan(&product.AtualizadoEm)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProductNotFound
		}
		return err
	}
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id string, tenantID string) error {
	query := `
		UPDATE products
		SET is_active = FALSE, atualizado_em = CURRENT_TIMESTAMP
		WHERE id = $1 AND tenant_id = $2 AND is_active = TRUE
	`
	tag, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}
