package contact

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

// Handler gerencia as requisições HTTP para o módulo de contatos (clientes e fornecedores).
type Handler struct {
	service Service
}

// NewHandler cria uma nova instância do Handler de contatos.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateContact godoc
// @Summary      Criar novo contato
// @Description  Cadastra um novo cliente ou fornecedor vinculado ao tenant autenticado.
// @Tags         contatos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body ContactRequest true "Dados do contato"
// @Success      201  {object}  Contact
// @Failure      400  {object}  map[string]string "Dados inválidos ou documento já cadastrado no tenant"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/contacts [post]
func (h *Handler) CreateContact(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	var req ContactRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	created, err := h.service.CreateContact(c.Request().Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrDocumentAlreadyExists) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusCreated, created)
}

// ListContacts godoc
// @Summary      Listar contatos do tenant
// @Description  Retorna todos os contatos do tenant autenticado, com filtros opcionais por cliente ou fornecedor.
// @Tags         contatos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        is_customer  query     bool  false  "Filtrar por clientes (true/false)"
// @Param        is_supplier  query     bool  false  "Filtrar por fornecedores (true/false)"
// @Success      200  {array}   Contact
// @Failure      400  {object}  map[string]string "Parâmetros de filtro inválidos"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/contacts [get]
func (h *Handler) ListContacts(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	var isCustomer *bool
	if raw := c.QueryParam("is_customer"); raw != "" {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "parâmetro is_customer inválido (esperado true ou false)"})
		}
		isCustomer = &val
	}

	var isSupplier *bool
	if raw := c.QueryParam("is_supplier"); raw != "" {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "parâmetro is_supplier inválido (esperado true ou false)"})
		}
		isSupplier = &val
	}

	contacts, err := h.service.ListContacts(c.Request().Context(), tenantID, isCustomer, isSupplier)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, contacts)
}

// GetContactByID godoc
// @Summary      Obter contato por ID
// @Description  Retorna os detalhes de um contato específico pertencente ao tenant autenticado.
// @Tags         contatos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID do Contato"
// @Success      200  {object}  Contact
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Contato não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/contacts/{id} [get]
func (h *Handler) GetContactByID(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	item, err := h.service.GetContactByID(c.Request().Context(), id, tenantID)
	if err != nil {
		if errors.Is(err, ErrContactNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, item)
}

// UpdateContact godoc
// @Summary      Atualizar contato
// @Description  Atualiza os dados de um contato existente pertencente ao tenant autenticado.
// @Tags         contatos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id       path      string          true  "ID do Contato"
// @Param        request  body      ContactRequest  true  "Novos dados do contato"
// @Success      200  {object}  Contact
// @Failure      400  {object}  map[string]string "Dados inválidos ou documento já cadastrado no tenant"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Contato não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/contacts/{id} [put]
func (h *Handler) UpdateContact(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	var req ContactRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "corpo da requisição inválido"})
	}

	updated, err := h.service.UpdateContact(c.Request().Context(), id, tenantID, &req)
	if err != nil {
		if errors.Is(err, ErrContactNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, ErrDocumentAlreadyExists) || isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.JSON(http.StatusOK, updated)
}

// DeleteContact godoc
// @Summary      Remover contato
// @Description  Remove um contato pertencente ao tenant autenticado.
// @Tags         contatos
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID do Contato"
// @Success      204  "Contato removido com sucesso"
// @Failure      401  {object}  map[string]string "Não autorizado"
// @Failure      404  {object}  map[string]string "Contato não encontrado"
// @Failure      500  {object}  map[string]string "Erro interno no servidor"
// @Router       /api/v1/contacts/{id} [delete]
func (h *Handler) DeleteContact(c *echo.Context) error {
	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "tenant_id ausente no contexto"})
	}

	id := c.Param("id")
	if err := h.service.DeleteContact(c.Request().Context(), id, tenantID); err != nil {
		if errors.Is(err, ErrContactNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erro interno no servidor"})
	}

	return c.NoContent(http.StatusNoContent)
}

func isValidationError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "obrigatório") ||
		strings.Contains(msg, "inválido") ||
		strings.Contains(msg, "deve conter")
}
