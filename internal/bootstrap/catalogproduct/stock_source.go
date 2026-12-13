package catalogproductbootstrap

import (
	"os"

	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	"github.com/dujiao-next/internal/modules/catalog/product/infrastructure/gormstore"
	"github.com/dujiao-next/internal/modules/catalog/product/infrastructure/publicstock"

	"gorm.io/gorm"
)

func NewStockSourceService(db *gorm.DB) *stocksource.Service {
	return stocksource.NewService(gormstore.NewStockSourceStore(db), publicstock.NewGateway(), os.Getenv("WANGSHOP_LEGACY_STOCK_SOURCE_URL"))
}
