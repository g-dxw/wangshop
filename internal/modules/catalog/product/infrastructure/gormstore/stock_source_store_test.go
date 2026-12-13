package gormstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type stockSourceGatewayStub struct {
	product *stocksource.SourceProduct
	err     error
	before  func(context.Context) error
	lastURL string
}

func (g *stockSourceGatewayStub) ListProducts(_ context.Context, sourceURL string) ([]stocksource.SourceProduct, error) {
	g.lastURL = sourceURL
	if g.err != nil {
		return nil, g.err
	}
	return []stocksource.SourceProduct{*g.product}, nil
}

func (g *stockSourceGatewayStub) GetProduct(ctx context.Context, sourceURL, _ string) (*stocksource.SourceProduct, error) {
	g.lastURL = sourceURL
	if g.before != nil {
		if err := g.before(ctx); err != nil {
			return nil, err
		}
	}
	return g.product, g.err
}

func stockCount(value int) *int { return &value }

func setupStockSourceTest(t *testing.T) (*stocksource.Service, *StockSourceStore, *stockSourceGatewayStub, *productdomain.Product, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:stock_source_%d?mode=memory&cache=shared", time.Now().UnixNano())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&productdomain.Product{}, &productdomain.ProductSKU{}); err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	product := &productdomain.Product{
		CategoryID: 1, Slug: "local-stock-source", TitleJSON: jsonmap.JSON{"zh-CN": "retain title"}, ContentJSON: jsonmap.JSON{"en-US": "retain content"},
		FulfillmentType: constants.FulfillmentTypeManual, PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
		ManualStockTotal: 13, ManualStockLocked: 2, ManualStockSold: 9, IsActive: true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatal(err)
	}
	first := &productdomain.ProductSKU{ProductID: product.ID, SKUCode: "FIRST", PriceAmount: money.FromDecimal(decimal.NewFromInt(100)), ManualStockTotal: 8, ManualStockLocked: 2, ManualStockSold: 7, IsActive: true}
	second := &productdomain.ProductSKU{ProductID: product.ID, SKUCode: "SECOND", PriceAmount: money.FromDecimal(decimal.NewFromInt(100)), ManualStockTotal: 5, ManualStockSold: 2, IsActive: true}
	if err := db.Create(first).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(second).Error; err != nil {
		t.Fatal(err)
	}
	gateway := &stockSourceGatewayStub{product: &stocksource.SourceProduct{
		ID: 80, Slug: "chosen-source", IsActive: true,
		SKUs: []stocksource.SourceSKU{{ID: 81, IsActive: true, Available: stockCount(10)}, {ID: 82, IsActive: true, Available: stockCount(4)}},
	}}
	store := NewStockSourceStore(db)
	service := stocksource.NewService(store, gateway, "")
	if _, err := service.SaveConfig(context.Background(), product.ID, stocksource.ConfigInput{
		SourceURL:         "https://source.example/shop",
		SourceProductSlug: "chosen-source", SKUMappings: []stocksource.SKUMapping{{LocalSKUID: first.ID, UpstreamSKUID: 81}, {LocalSKUID: second.ID, UpstreamSKUID: 82}},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetByID(product.ID)
	if err != nil {
		t.Fatal(err)
	}
	return service, store, gateway, loaded, db
}

func TestStockSourceSyncPreservesFieldsAndUsesLatestReservation(t *testing.T) {
	service, store, gateway, before, db := setupStockSourceTest(t)
	gateway.before = func(ctx context.Context) error {
		result := db.WithContext(ctx).Model(&productdomain.ProductSKU{}).Where("id = ?", before.SKUs[0].ID).
			Updates(map[string]interface{}{"manual_stock_total": gorm.Expr("manual_stock_total - 1"), "manual_stock_locked": gorm.Expr("manual_stock_locked + 1")})
		return result.Error
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	config, err := service.Sync(ctx, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if config.LastSyncedAt == nil {
		t.Fatal("successful sync must record its time")
	}
	after, err := store.GetByID(before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.SKUs[0].ManualStockTotal != 7 || after.SKUs[1].ManualStockTotal != 4 || after.ManualStockTotal != 11 {
		t.Fatalf("stock should subtract current reservation: %#v", after.SKUs)
	}
	if after.SKUs[0].ManualStockLocked != 3 || after.SKUs[0].ManualStockSold != 7 || after.ManualStockLocked != before.ManualStockLocked || after.ManualStockSold != before.ManualStockSold {
		t.Fatal("sync overwrote order reservation/sold counters")
	}
	if after.FulfillmentType != before.FulfillmentType || after.IsActive != before.IsActive || !after.PriceAmount.Equal(before.PriceAmount.Decimal) || after.TitleJSON["zh-CN"] != "retain title" || after.ContentJSON["en-US"] != "retain content" {
		t.Fatal("sync changed fulfillment, publication, prices, or content")
	}
	encoded, err := json.Marshal(after)
	if err != nil || strings.Contains(string(encoded), "chosen-source") || strings.Contains(string(encoded), "stock_source") || strings.Contains(string(encoded), "stock_synced_at") {
		t.Fatalf("private source fields leaked through product JSON: %s, %v", encoded, err)
	}
}

func TestStockSourceSyncRefusesHiddenAndNetworkErrorsWithoutPartialWrites(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		sku  stocksource.SourceSKU
		want error
	}{
		{name: "quantity absent", sku: stocksource.SourceSKU{ID: 82, IsActive: true}, want: stocksource.ErrStockHidden},
		{name: "masked quantity", sku: stocksource.SourceSKU{ID: 82, IsActive: true, Available: stockCount(1), QuantityHidden: true}, want: stocksource.ErrStockHidden},
		{name: "network failure", err: stocksource.ErrSourceUnavailable, want: stocksource.ErrSourceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, store, gateway, before, _ := setupStockSourceTest(t)
			gateway.err = test.err
			gateway.product.SKUs[1] = test.sku
			if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, test.want) {
				t.Fatalf("got %v want %v", err, test.want)
			}
			after, err := store.GetByID(before.ID)
			if err != nil {
				t.Fatal(err)
			}
			if after.SKUs[0].ManualStockTotal != before.SKUs[0].ManualStockTotal || after.SKUs[1].ManualStockTotal != before.SKUs[1].ManualStockTotal || after.StockSyncedAt != nil {
				t.Fatal("failed sync changed local stock or success timestamp")
			}
		})
	}
}

func TestStockSourceSyncUnlimitedMissingAndInactive(t *testing.T) {
	service, store, gateway, before, db := setupStockSourceTest(t)
	gateway.product.SKUs = []stocksource.SourceSKU{{ID: 81, IsActive: true, Available: stockCount(-1)}}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrStockBusy) {
		t.Fatalf("pending reservations must prevent switching to unlimited: %v", err)
	}
	if err := db.Model(&productdomain.ProductSKU{}).Where("id = ?", before.SKUs[0].ID).Update("manual_stock_locked", 0).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := service.Sync(context.Background(), before.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := store.GetByID(before.ID)
	if after.SKUs[0].ManualStockTotal != -1 || after.SKUs[1].ManualStockTotal != 0 || after.ManualStockTotal != -1 {
		t.Fatal("unlimited and missing SKU quantities were not preserved")
	}
	gateway.product.IsActive = false
	if _, err := service.Sync(context.Background(), before.ID); err != nil {
		t.Fatal(err)
	}
	after, _ = store.GetByID(before.ID)
	if after.SKUs[0].ManualStockTotal != 0 || after.ManualStockTotal != 0 || !after.IsActive || !after.SKUs[0].IsActive {
		t.Fatal("inactive source must zero stock without changing local publication")
	}
	gateway.err = stocksource.ErrSourceNotFound
	if _, err := service.Sync(context.Background(), before.ID); err != nil {
		t.Fatalf("deleted source should synchronize zero stock: %v", err)
	}
}

func TestStockSourceWriteUnlimitedRechecksReservations(t *testing.T) {
	_, store, _, before, db := setupStockSourceTest(t)
	skuID := before.SKUs[0].ID
	if err := db.Model(&productdomain.ProductSKU{}).Where("id = ?", skuID).Update("manual_stock_locked", 0).Error; err != nil {
		t.Fatal(err)
	}
	err := store.WithinTransaction(func(tx stocksource.TxRepository) error {
		current, err := tx.GetByID(before.ID)
		if err != nil {
			return err
		}
		if current.SKUs[0].ManualStockLocked != 0 {
			t.Fatal("expected an unreserved snapshot")
		}
		// Model an order reservation arriving after the service's snapshot.
		if err := tx.(*StockSourceStore).db.Model(&productdomain.ProductSKU{}).Where("id = ?", skuID).
			Updates(map[string]interface{}{"manual_stock_total": gorm.Expr("manual_stock_total - 1"), "manual_stock_locked": 1}).Error; err != nil {
			return err
		}
		return tx.SetStock(before.ID, map[uint]int{skuID: constants.ManualStockUnlimited}, time.Now())
	})
	if !errors.Is(err, stocksource.ErrStockBusy) {
		t.Fatalf("unlimited inventory must reject reservations created after the snapshot: %v", err)
	}
	after, err := store.GetByID(before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.SKUs[0].ManualStockTotal != before.SKUs[0].ManualStockTotal || after.StockSyncedAt != nil {
		t.Fatal("rejected unlimited inventory changed the stock or success timestamp")
	}
}

func TestStockSourceSaveRequiresCompleteExplicitUniqueMappings(t *testing.T) {
	service, store, _, before, _ := setupStockSourceTest(t)
	for _, mappings := range [][]stocksource.SKUMapping{
		{{LocalSKUID: before.SKUs[0].ID, UpstreamSKUID: 81}},
		{{LocalSKUID: before.SKUs[0].ID, UpstreamSKUID: 81}, {LocalSKUID: before.SKUs[1].ID, UpstreamSKUID: 81}},
		{{LocalSKUID: before.SKUs[0].ID, UpstreamSKUID: 81}, {LocalSKUID: 99999, UpstreamSKUID: 82}},
		{{LocalSKUID: before.SKUs[0].ID, UpstreamSKUID: 81}, {LocalSKUID: before.SKUs[1].ID, UpstreamSKUID: 99999}},
	} {
		if _, err := service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{SourceURL: before.StockSourceURL, SourceProductSlug: "chosen-source", SKUMappings: mappings}); !errors.Is(err, stocksource.ErrInvalidConfig) {
			t.Fatalf("invalid mappings accepted: %#v, %v", mappings, err)
		}
	}
	config, err := service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{})
	if err != nil || config.SourceURL != "" || config.SourceProductSlug != "" || len(config.SKUMappings) != 0 {
		t.Fatalf("could not clear source configuration: %#v %v", config, err)
	}
	after, _ := store.GetByID(before.ID)
	if after.SKUs[0].ManualStockTotal != before.SKUs[0].ManualStockTotal {
		t.Fatal("changing source configuration changed actual inventory")
	}
}

func TestStockSourceSyncRejectsConfigurationChangedDuringHTTP(t *testing.T) {
	service, store, gateway, before, db := setupStockSourceTest(t)
	gateway.before = func(ctx context.Context) error {
		return db.WithContext(ctx).Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("stock_source_slug", "another-source").Error
	}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrConfigChanged) {
		t.Fatalf("stale source configuration must abort: %v", err)
	}
	after, _ := store.GetByID(before.ID)
	if after.SKUs[0].ManualStockTotal != before.SKUs[0].ManualStockTotal {
		t.Fatal("stale HTTP response overwrote stock")
	}
}

func TestStockSourceSyncRejectsResponseOlderThanCompletedSync(t *testing.T) {
	service, _, gateway, before, db := setupStockSourceTest(t)
	gateway.before = func(ctx context.Context) error {
		return db.WithContext(ctx).Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("stock_synced_at", time.Now()).Error
	}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrConfigChanged) {
		t.Fatalf("older in-flight response must not overwrite completed sync: %v", err)
	}
}

func TestStockSourceSavingSameConfigurationKeepsSnapshotLimit(t *testing.T) {
	service, store, _, before, _ := setupStockSourceTest(t)
	config, err := service.Sync(context.Background(), before.ID)
	if err != nil {
		t.Fatal(err)
	}
	canonicalEquivalentURL := strings.Replace(config.SourceURL, "source.example", "SOURCE.example:443", 1) + "/"
	if _, err := service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{SourceURL: canonicalEquivalentURL, SourceProductSlug: config.SourceProductSlug, SKUMappings: config.SKUMappings}); err != nil {
		t.Fatal(err)
	}
	after, err := store.GetByID(before.ID)
	if err != nil || after.StockSyncedAt == nil || !after.StockSyncedAt.Equal(*config.LastSyncedAt) || after.SKUs[0].StockSourceAvailable == nil || *after.SKUs[0].StockSourceAvailable != 10 {
		t.Fatalf("unchanged configuration must preserve snapshot and cancellation limit: %#v %v", after, err)
	}
}

func TestStockSourceSyncRevalidatesDuplicateMappings(t *testing.T) {
	service, _, _, before, db := setupStockSourceTest(t)
	if err := db.Model(&productdomain.ProductSKU{}).Where("id = ?", before.SKUs[1].ID).Update("stock_source_sku_id", 81).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrInvalidConfig) {
		t.Fatalf("duplicate source mapping must not duplicate available stock: %v", err)
	}
}

func TestStockSourceConvertPreservesProductAndRefusesMappedProducts(t *testing.T) {
	service, store, _, before, db := setupStockSourceTest(t)
	if err := db.Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("fulfillment_type", constants.FulfillmentTypeAuto).Error; err != nil {
		t.Fatal(err)
	}
	if err := service.ConvertToManual(before.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := store.GetByID(before.ID)
	if after.FulfillmentType != constants.FulfillmentTypeManual || !after.IsActive || !after.PriceAmount.Equal(before.PriceAmount.Decimal) {
		t.Fatal("manual conversion changed unrelated product properties")
	}
	if err := db.Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("is_mapped", true).Error; err != nil {
		t.Fatal(err)
	}
	if err := service.ConvertToManual(before.ID); !errors.Is(err, stocksource.ErrMappedProduct) {
		t.Fatalf("mapped product conversion must be rejected: %v", err)
	}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrMappedProduct) {
		t.Fatalf("mapped product stock synchronization must be rejected: %v", err)
	}
}

func TestStockSourceNewBindingRequiresExplicitSourceURL(t *testing.T) {
	service, _, gateway, before, _ := setupStockSourceTest(t)
	config, err := service.GetConfig(before.ID)
	if err != nil {
		t.Fatal(err)
	}
	gateway.lastURL = ""
	if _, err := service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{SourceProductSlug: config.SourceProductSlug, SKUMappings: config.SKUMappings}); !errors.Is(err, stocksource.ErrInvalidSourceURL) {
		t.Fatalf("new binding without source URL must not use legacy default: %v", err)
	}
	if gateway.lastURL != "" {
		t.Fatal("invalid source URL triggered an HTTP lookup")
	}
}

func TestStockSourceLegacyURLFallbackOnlyAppliesToExistingBinding(t *testing.T) {
	service, store, gateway, before, db := setupStockSourceTest(t)
	if err := db.Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("stock_source_url", "").Error; err != nil {
		t.Fatal(err)
	}
	gateway.lastURL = ""
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrInvalidSourceURL) || gateway.lastURL != "" {
		t.Fatalf("missing legacy origin must not trigger a request: %s %v", gateway.lastURL, err)
	}
	const legacyURL = "https://legacy.example"
	service = stocksource.NewService(store, gateway, legacyURL)
	config, err := service.GetConfig(before.ID)
	if err != nil || config.SourceURL != legacyURL {
		t.Fatalf("legacy binding lost its source: %#v %v", config, err)
	}
	if _, err := service.Sync(context.Background(), before.ID); err != nil || gateway.lastURL != legacyURL {
		t.Fatalf("legacy sync must use old origin: %s %v", gateway.lastURL, err)
	}
	config, err = service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{})
	if err != nil || config.SourceURL != "" || config.SourceProductSlug != "" {
		t.Fatalf("empty configuration must not inherit legacy origin: %#v %v", config, err)
	}
}

func TestStockSourceSwitchingSitesResetsSnapshotWithIdenticalProductAndSKUIds(t *testing.T) {
	service, store, gateway, before, _ := setupStockSourceTest(t)
	config, err := service.Sync(context.Background(), before.ID)
	if err != nil {
		t.Fatal(err)
	}
	config, err = service.SaveConfig(context.Background(), before.ID, stocksource.ConfigInput{
		SourceURL: "https://ALTERNATE.example:443/prefix/", SourceProductSlug: config.SourceProductSlug, SKUMappings: config.SKUMappings,
	})
	if err != nil || config.SourceURL != "https://alternate.example/prefix" || config.LastSyncedAt != nil {
		t.Fatalf("changing site must reset the inventory snapshot: %#v %v", config, err)
	}
	after, err := store.GetByID(before.ID)
	if err != nil || after.StockSourceURL != config.SourceURL || after.SKUs[0].StockSourceAvailable != nil || after.SKUs[0].ManualStockTotal != 8 {
		t.Fatalf("switching source must preserve actual inventory and clear the old cap: %#v %v", after, err)
	}
	if _, err := service.Sync(context.Background(), before.ID); err != nil || gateway.lastURL != "https://alternate.example/prefix" {
		t.Fatalf("sync fetched the old origin after changing sites: %s %v", gateway.lastURL, err)
	}
}

func TestStockSourceProductsKeepIndependentSites(t *testing.T) {
	service, _, gateway, first, db := setupStockSourceTest(t)
	second := &productdomain.Product{CategoryID: 1, Slug: "another-local-product", TitleJSON: jsonmap.JSON{"zh-CN": "another product"}, FulfillmentType: constants.FulfillmentTypeManual}
	if err := db.Create(second).Error; err != nil {
		t.Fatal(err)
	}
	sku := &productdomain.ProductSKU{ProductID: second.ID, SKUCode: "SECOND-PRODUCT", IsActive: true}
	if err := db.Create(sku).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveConfig(context.Background(), second.ID, stocksource.ConfigInput{
		SourceURL: "https://another.example", SourceProductSlug: "chosen-source", SKUMappings: []stocksource.SKUMapping{{LocalSKUID: sku.ID, UpstreamSKUID: 81}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Sync(context.Background(), first.ID); err != nil || gateway.lastURL != "https://source.example/shop" {
		t.Fatalf("first product site changed: %s %v", gateway.lastURL, err)
	}
	if _, err := service.Sync(context.Background(), second.ID); err != nil || gateway.lastURL != "https://another.example" {
		t.Fatalf("second product did not keep its own site: %s %v", gateway.lastURL, err)
	}
	if _, err := service.ListSourceProducts(context.Background(), "https://LIST.example:443/catalog/"); err != nil || gateway.lastURL != "https://list.example/catalog" {
		t.Fatalf("listing products did not use normalized requested site: %s %v", gateway.lastURL, err)
	}
}

func TestStockSourceSyncRejectsSiteChangedDuringHTTP(t *testing.T) {
	service, store, gateway, before, db := setupStockSourceTest(t)
	gateway.before = func(ctx context.Context) error {
		return db.WithContext(ctx).Model(&productdomain.Product{}).Where("id = ?", before.ID).Update("stock_source_url", "https://another.example").Error
	}
	if _, err := service.Sync(context.Background(), before.ID); !errors.Is(err, stocksource.ErrConfigChanged) {
		t.Fatalf("stale response from a previous site must abort: %v", err)
	}
	after, err := store.GetByID(before.ID)
	if err != nil || after.SKUs[0].ManualStockTotal != before.SKUs[0].ManualStockTotal || after.StockSyncedAt != nil {
		t.Fatalf("stale previous-site response overwrote stock: %#v %v", after, err)
	}
}
