package product

import (
	"errors"
	"strings"
)

// CategoryRequest represents the payload for creating or updating a product category.
type CategoryRequest struct {
	Nome string `json:"nome"`
}

// Validate checks and normalizes CategoryRequest fields.
func (r *CategoryRequest) Validate() error {
	r.Nome = strings.TrimSpace(r.Nome)
	if r.Nome == "" {
		return errors.New("nome da categoria é obrigatório")
	}
	return nil
}

// ProductRequest represents the payload for creating or updating a product.
type ProductRequest struct {
	CategoriaID   *string `json:"categoria_id"`
	CodigoSKU     string  `json:"codigo_sku"`
	Nome          string  `json:"nome"`
	PrecoCusto    float64 `json:"preco_custo"`
	PrecoVenda    float64 `json:"preco_venda"`
	UnidadeMedida string  `json:"unidade_medida"`
	IsActive      *bool   `json:"is_active"`
}

// Validate checks and normalizes ProductRequest fields.
func (r *ProductRequest) Validate() error {
	r.Nome = strings.TrimSpace(r.Nome)
	if r.Nome == "" {
		return errors.New("nome do produto é obrigatório")
	}

	r.CodigoSKU = strings.ToUpper(strings.TrimSpace(r.CodigoSKU))
	if r.CodigoSKU == "" {
		return errors.New("código SKU é obrigatório")
	}

	if r.PrecoCusto < 0 {
		return errors.New("preço de custo não pode ser negativo")
	}

	if r.PrecoVenda < r.PrecoCusto {
		return errors.New("preço de venda não pode ser menor que o preço de custo")
	}

	r.UnidadeMedida = strings.ToUpper(strings.TrimSpace(r.UnidadeMedida))
	if r.UnidadeMedida == "" {
		r.UnidadeMedida = "UN"
	}

	if r.CategoriaID != nil {
		trimmed := strings.TrimSpace(*r.CategoriaID)
		if trimmed == "" {
			r.CategoriaID = nil
		} else {
			r.CategoriaID = &trimmed
		}
	}

	return nil
}
