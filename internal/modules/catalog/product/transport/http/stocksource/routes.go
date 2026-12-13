package stocksourcehttp

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers explicit manual inventory operations.
func RegisterAdminRoutes(admin gin.IRoutes, handler *StockSourceHandler) {
	if admin == nil || handler == nil {
		panic("catalog stock source routes: required dependency is nil")
	}
	admin.GET("/stock-source-products", handler.ListSourceProducts)
	admin.GET("/products/:id/stock-source", handler.GetConfig)
	admin.PUT("/products/:id/stock-source", handler.SaveConfig)
	admin.POST("/products/:id/sync-stock", handler.Sync)
	admin.POST("/products/batch-sync-stock", handler.BatchSync)
	admin.POST("/products/batch-manual-delivery", handler.BatchManualDelivery)
}
