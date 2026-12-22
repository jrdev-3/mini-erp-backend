package product

import (
	"github.com/labstack/echo/v5"
)

// RegisterRoutes registers product and category endpoints in the Echo router.
// All routes require JWT authentication and multi-tenant isolation via tenant_id.
func RegisterRoutes(g *echo.Group, h *Handler, authMiddleware echo.MiddlewareFunc) {
	categories := g.Group("/categories", authMiddleware)
	categories.POST("", h.CreateCategory)
	categories.GET("", h.ListCategories)

	products := g.Group("/products", authMiddleware)
	products.POST("", h.CreateProduct)
	products.GET("", h.ListProducts)
	products.GET("/:id", h.GetProductByID)
	products.PUT("/:id", h.UpdateProduct)
	products.DELETE("/:id", h.DeleteProduct)
}
