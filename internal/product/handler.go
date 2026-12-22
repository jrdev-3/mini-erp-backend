package product

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

// Handler handles HTTP requests for product categories and products.
type Handler struct {
	service Service
}

// NewHandler creates a new product Handler instance.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateCategory godoc
// @Summary      Criar categoria de produto
// @Description  Cadastra uma nova categoria de produto vinculada ao tenant autenticado.
// @Tags         produtos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body CategoryRequest true "Dados da categoria"
// @Success      201  {object}  Category
// @Failure      400  {object}  map[string]string "Dados inválidos ou categoria já cadastrada no tenant"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/categories [post]
func (h *Handler) CreateCategory(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	var req CategoryRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	created, err := h.service.CreateCategory(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrCategoryAlreadyExists) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusCreated, created)
}

// ListCategories godoc
// @Summary      Listar categorias do tenant
// @Description  Retorna todas as categorias de produto do tenant autenticado.
// @Tags         produtos
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   Category
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/categories [get]
func (h *Handler) ListCategories(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	categories, err := h.service.ListCategories(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, categories)
}

// CreateProduct godoc
// @Summary      Criar novo produto
// @Description  Cadastra um novo produto no catálogo do tenant autenticado.
// @Tags         produtos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body ProductRequest true "Dados do produto"
// @Success      201  {object}  Product
// @Failure      400  {object}  map[string]string "Dados inválidos ou SKU já cadastrado no tenant"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Categoria informada não encontrada"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/products [post]
func (h *Handler) CreateProduct(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	var req ProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	created, err := h.service.CreateProduct(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, ErrSKUAlreadyExists) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusCreated, created)
}

// ListProducts godoc
// @Summary      Listar produtos ativos do tenant
// @Description  Retorna os produtos ativos do tenant com paginação e filtros opcionais por nome, SKU e categoria.
// @Tags         produtos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        nome          query     string  false  "Filtrar por nome (busca parcial)"
// @Param        codigo_sku    query     string  false  "Filtrar por código SKU exato"
// @Param        categoria_id  query     string  false  "Filtrar por ID da categoria"
// @Param        page          query     int     false  "Página (padrão 1)"
// @Param        limit         query     int     false  "Itens por página (padrão 20, máx 100)"
// @Success      200  {array}   Product
// @Failure      400  {object}  map[string]string "Parâmetros de paginação inválidos"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/products [get]
func (h *Handler) ListProducts(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	filter := ProductFilter{
		Nome:        c.QueryParam("nome"),
		CodigoSKU:   c.QueryParam("codigo_sku"),
		CategoriaID: c.QueryParam("categoria_id"),
	}

	if raw := c.QueryParam("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "parâmetro page inválido"})
		}
		filter.Page = page
	}

	if raw := c.QueryParam("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "parâmetro limit inválido"})
		}
		filter.Limit = limit
	}

	products, err := h.service.ListProducts(c.Request().Context(), tenantID, filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, products)
}

// GetProductByID godoc
// @Summary      Obter produto por ID
// @Description  Retorna os detalhes de um produto específico pertencente ao tenant autenticado.
// @Tags         produtos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID do Produto"
// @Success      200  {object}  Product
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Produto não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/products/{id} [get]
func (h *Handler) GetProductByID(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	item, err := h.service.GetProductByID(c.Request().Context(), id, tenantID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, item)
}

// UpdateProduct godoc
// @Summary      Atualizar produto
// @Description  Atualiza os dados de um produto existente pertencente ao tenant autenticado.
// @Tags         produtos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id       path      string          true  "ID do Produto"
// @Param        request  body      ProductRequest  true  "Novos dados do produto"
// @Success      200  {object}  Product
// @Failure      400  {object}  map[string]string "Dados inválidos ou SKU já cadastrado no tenant"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Produto ou categoria não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/products/{id} [put]
func (h *Handler) UpdateProduct(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	var req ProductRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	updated, err := h.service.UpdateProduct(c.Request().Context(), id, tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) || errors.Is(err, ErrCategoryNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, ErrSKUAlreadyExists) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, updated)
}

// DeleteProduct godoc
// @Summary      Desativar produto
// @Description  Realiza a exclusão lógica (is_active = false) de um produto do tenant autenticado.
// @Tags         produtos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID do Produto"
// @Success      204  "Produto desativado com sucesso"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Produto não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/products/{id} [delete]
func (h *Handler) DeleteProduct(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	if err := h.service.DeleteProduct(c.Request().Context(), id, tenantID); err != nil {
		if errors.Is(err, ErrProductNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.NoContent(http.StatusNoContent)
}

func isValidationError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "obrigatório") ||
		strings.Contains(msg, "obrigatória") ||
		strings.Contains(msg, "inválido") ||
		strings.Contains(msg, "negativo") ||
		strings.Contains(msg, "menor que")
}
