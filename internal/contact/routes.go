package contact

import (
	"github.com/labstack/echo/v5"
)

// RegisterRoutes registra os endpoints do módulo contact no roteador do Echo.
// Todas as rotas exigem autenticação JWT e isolamento multi-tenant via tenant_id no contexto.
func RegisterRoutes(g *echo.Group, h *Handler, authMiddleware echo.MiddlewareFunc) {
	contacts := g.Group("/contacts", authMiddleware)
	contacts.POST("", h.CreateContact)
	contacts.GET("", h.ListContacts)
	contacts.GET("/:id", h.GetContactByID)
	contacts.PUT("/:id", h.UpdateContact)
	contacts.DELETE("/:id", h.DeleteContact)
}
