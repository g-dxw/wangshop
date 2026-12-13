package gormstore

import (
	"errors"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// StockSourceStore keeps inventory-source writes separate from full product
// saves so an inventory refresh cannot overwrite prices or order counters.
type StockSourceStore struct {
	db            *gorm.DB
	inTransaction bool
}

var _ stocksource.Repository = (*StockSourceStore)(nil)
var _ stocksource.TxRepository = (*StockSourceStore)(nil)

func NewStockSourceStore(db *gorm.DB) *StockSourceStore {
	return &StockSourceStore{db: db}
}

func (s *StockSourceStore) GetByID(id uint) (*productdomain.Product, error) {
	var product productdomain.Product
	query := s.db.Where("products.id = ? AND products.deleted_at IS NULL", id)
	if s.inTransaction {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := query.Preload("SKUs", "deleted_at IS NULL").First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (s *StockSourceStore) WithinTransaction(fn func(stocksource.TxRepository) error) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		return fn(&StockSourceStore{db: tx, inTransaction: true})
	})
}

func (s *StockSourceStore) SetSource(productID uint, sourceURL, slug string, mappings []stocksource.SKUMapping) error {
	if err := s.db.Model(&productdomain.ProductSKU{}).
		Where("product_id = ? AND deleted_at IS NULL", productID).
		Updates(map[string]interface{}{"stock_source_sku_id": 0, "stock_source_available": nil}).Error; err != nil {
		return err
	}
	for _, mapping := range mappings {
		result := s.db.Model(&productdomain.ProductSKU{}).
			Where("id = ? AND product_id = ? AND deleted_at IS NULL", mapping.LocalSKUID, productID).
			Update("stock_source_sku_id", mapping.UpstreamSKUID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return stocksource.ErrConfigChanged
		}
	}
	return s.db.Model(&productdomain.Product{}).
		Where("id = ? AND deleted_at IS NULL", productID).
		Updates(map[string]interface{}{"stock_source_url": sourceURL, "stock_source_slug": slug, "stock_synced_at": nil}).Error
}

func (s *StockSourceStore) SetStock(productID uint, stocks map[uint]int, at time.Time) error {
	for id, quantity := range stocks {
		available := interface{}(constants.ManualStockUnlimited)
		if quantity != constants.ManualStockUnlimited {
			available = gorm.Expr("CASE WHEN ? > manual_stock_locked THEN ? - manual_stock_locked ELSE 0 END", quantity, quantity)
		}
		query := s.db.Model(&productdomain.ProductSKU{}).
			Where("id = ? AND product_id = ? AND deleted_at IS NULL AND is_active = ?", id, productID, true)
		if quantity == constants.ManualStockUnlimited {
			// A reservation can be created after the service reads the SKU on
			// PostgreSQL, so enforce this invariant in the atomic update too.
			query = query.Where("manual_stock_locked = 0")
		}
		result := query.Updates(map[string]interface{}{"manual_stock_total": available, "stock_source_available": quantity})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			if quantity == constants.ManualStockUnlimited {
				return stocksource.ErrStockBusy
			}
			return stocksource.ErrConfigChanged
		}
	}
	var totals struct {
		Total     int
		Unlimited int
	}
	if err := s.db.Model(&productdomain.ProductSKU{}).
		Where("product_id = ? AND deleted_at IS NULL AND is_active = ?", productID, true).
		Select("COALESCE(SUM(CASE WHEN manual_stock_total > 0 THEN manual_stock_total ELSE 0 END), 0) AS total, COALESCE(SUM(CASE WHEN manual_stock_total = -1 THEN 1 ELSE 0 END), 0) AS unlimited").
		Scan(&totals).Error; err != nil {
		return err
	}
	if totals.Unlimited > 0 {
		totals.Total = constants.ManualStockUnlimited
	}
	return s.db.Model(&productdomain.Product{}).
		Where("id = ? AND deleted_at IS NULL", productID).
		Updates(map[string]interface{}{"manual_stock_total": totals.Total, "stock_synced_at": at}).Error
}

func (s *StockSourceStore) SetManualDelivery(productID uint) error {
	return s.db.Model(&productdomain.Product{}).
		Where("id = ? AND deleted_at IS NULL", productID).
		Update("fulfillment_type", constants.FulfillmentTypeManual).Error
}
