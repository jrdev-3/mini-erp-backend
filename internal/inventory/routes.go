package inventory

import (
	"github.com/labstack/echo/v5"
)

// RegisterRoutes registers inventory endpoints in the Echo router.
// All routes require JWT authentication and multi-tenant isolation via tenant_id.
func RegisterRoutes(g *echo.Group, h *Handler, authMiddleware echo.MiddlewareFunc) {
	inv := g.Group("/inventory", authMiddleware)
	inv.GET("/stock", h.ListStock)
	inv.GET("/stock/:product_id", h.GetStockByProduct)
	inv.POST("/movements", h.RegisterMovement)
	inv.GET("/movements/:product_id", h.ListMovementsByProduct)
}
