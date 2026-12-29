package inventory

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// Handler handles HTTP requests for the inventory module.
type Handler struct {
	service Service
}

// NewHandler creates a new inventory Handler instance.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// ListStock godoc
// @Summary      Listar saldos de estoque
// @Description  Retorna todos os saldos de estoque registrados para o tenant autenticado.
// @Tags         estoque
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   Stock
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/inventory/stock [get]
func (h *Handler) ListStock(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	items, err := h.service.ListStock(c.Request().Context(), tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, items)
}

// GetStockByProduct godoc
// @Summary      Obter saldo de estoque de um produto
// @Description  Retorna o saldo atual e mínimo de um produto específico do tenant autenticado.
// @Tags         estoque
// @Produce      json
// @Security     ApiKeyAuth
// @Param        product_id   path      string  true  "ID do Produto"
// @Success      200  {object}  Stock
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Saldo de estoque não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/inventory/stock/{product_id} [get]
func (h *Handler) GetStockByProduct(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	productID := c.Param("product_id")
	item, err := h.service.GetStockByProduct(c.Request().Context(), productID, tenantID)
	if err != nil {
		if errors.Is(err, ErrStockNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, item)
}

// RegisterMovement godoc
// @Summary      Registrar movimentação de estoque
// @Description  Registra uma movimentação manual (ENTRADA_COMPRA, SAIDA_VENDA, AJUSTE_INVENTARIO ou PERDA) de forma atômica, impedindo estoque negativo.
// @Tags         estoque
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body ManualMovementRequest true "Dados da movimentação"
// @Success      201  {object}  MovementResponse
// @Failure      400  {object}  map[string]string "Dados inválidos ou saldo insuficiente"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/inventory/movements [post]
func (h *Handler) RegisterMovement(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	var req ManualMovementRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	resp, err := h.service.RegisterManualMovement(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrInsufficientStock) || errors.Is(err, ErrInvalidMovementType) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusCreated, resp)
}

// ListMovementsByProduct godoc
// @Summary      Listar extrato de movimentações de um produto
// @Description  Retorna o histórico de movimentações de estoque de um produto específico do tenant autenticado.
// @Tags         estoque
// @Produce      json
// @Security     ApiKeyAuth
// @Param        product_id   path      string  true  "ID do Produto"
// @Success      200  {array}   Movement
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/inventory/movements/{product_id} [get]
func (h *Handler) ListMovementsByProduct(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	productID := c.Param("product_id")
	movements, err := h.service.ListMovementsByProduct(c.Request().Context(), productID, tenantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, movements)
}

func isValidationError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "obrigatório") ||
		strings.Contains(msg, "obrigatórios") ||
		strings.Contains(msg, "maior que zero")
}
