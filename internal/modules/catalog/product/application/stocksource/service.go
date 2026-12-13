package stocksource

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

var (
	ErrNotFound          = errors.New("stock source local product not found")
	ErrMappedProduct     = errors.New("automatically mapped products cannot use manual stock sources")
	ErrManualRequired    = errors.New("manual fulfillment is required")
	ErrInvalidConfig     = errors.New("invalid stock source configuration")
	ErrInvalidSourceURL  = errors.New("invalid public stock source URL")
	ErrSourceNotFound    = errors.New("stock source product not found")
	ErrSourceUnavailable = errors.New("stock source unavailable")
	ErrStockHidden       = errors.New("stock source does not expose exact quantities")
	ErrStockBusy         = errors.New("pending reservations must settle before switching to unlimited stock")
	ErrConfigChanged     = errors.New("stock source configuration changed during synchronization")
)

type SourceSKU struct {
	ID             uint         `json:"id"`
	SKUCode        string       `json:"sku_code"`
	SpecValues     jsonmap.JSON `json:"spec_values"`
	Available      *int         `json:"available"`
	StockStatus    string       `json:"stock_status"`
	QuantityHidden bool         `json:"quantity_hidden"`
	IsActive       bool         `json:"is_active"`
}

type SourceProduct struct {
	ID       uint         `json:"id"`
	Slug     string       `json:"slug"`
	Title    jsonmap.JSON `json:"title"`
	SKUs     []SourceSKU  `json:"skus"`
	IsActive bool         `json:"is_active"`
}

type SKUMapping struct {
	LocalSKUID    uint `json:"local_sku_id"`
	UpstreamSKUID uint `json:"upstream_sku_id"`
}

type ConfigInput struct {
	SourceURL         string       `json:"source_url"`
	SourceProductSlug string       `json:"source_product_slug"`
	SKUMappings       []SKUMapping `json:"sku_mappings"`
}

type Config struct {
	SourceURL         string       `json:"source_url"`
	SourceProductSlug string       `json:"source_product_slug"`
	SKUMappings       []SKUMapping `json:"sku_mappings"`
	LastSyncedAt      *time.Time   `json:"last_synced_at"`
}

type Gateway interface {
	ListProducts(context.Context, string) ([]SourceProduct, error)
	GetProduct(context.Context, string, string) (*SourceProduct, error)
}

type Repository interface {
	GetByID(uint) (*productdomain.Product, error)
	WithinTransaction(func(TxRepository) error) error
}

// TxRepository only exposes writes needed for manual stock operations. HTTP
// requests must complete before entering this transaction.
type TxRepository interface {
	GetByID(uint) (*productdomain.Product, error)
	SetSource(uint, string, string, []SKUMapping) error
	SetStock(uint, map[uint]int, time.Time) error
	SetManualDelivery(uint) error
}

type Service struct {
	repository      Repository
	gateway         Gateway
	legacySourceURL string
}

func NewService(repository Repository, gateway Gateway, legacySourceURL string) *Service {
	// Only pre-URL bindings can use this fallback. Never assume a supplier for a new shop.
	normalized, _ := NormalizeSourceURL(legacySourceURL)
	return &Service{repository: repository, gateway: gateway, legacySourceURL: normalized}
}

func (s *Service) ListSourceProducts(ctx context.Context, sourceURL string) ([]SourceProduct, error) {
	normalizedURL, err := NormalizeSourceURL(sourceURL)
	if err != nil {
		return nil, err
	}
	return s.gateway.ListProducts(ctx, normalizedURL)
}

func (s *Service) GetConfig(id uint) (Config, error) {
	product, err := s.repository.GetByID(id)
	if err != nil {
		return Config{}, err
	}
	if product == nil {
		return Config{}, ErrNotFound
	}
	return s.configFor(product), nil
}

func (s *Service) SaveConfig(ctx context.Context, id uint, input ConfigInput) (Config, error) {
	input.SourceProductSlug = strings.TrimSpace(input.SourceProductSlug)
	product, err := s.repository.GetByID(id)
	if err != nil {
		return Config{}, err
	}
	if err := validateManualProduct(product); err != nil {
		return Config{}, err
	}
	var source *SourceProduct
	if input.SourceProductSlug != "" {
		input.SourceURL, err = NormalizeSourceURL(input.SourceURL)
		if err != nil {
			return Config{}, err
		}
		if !validSlug(input.SourceProductSlug) {
			return Config{}, ErrInvalidConfig
		}
		source, err = s.gateway.GetProduct(ctx, input.SourceURL, input.SourceProductSlug)
		if err != nil {
			return Config{}, err
		}
		if source == nil || !source.IsActive || source.Slug != input.SourceProductSlug {
			return Config{}, ErrSourceNotFound
		}
	} else if len(input.SKUMappings) != 0 {
		return Config{}, ErrInvalidConfig
	} else {
		input.SourceURL = ""
	}
	if err := s.repository.WithinTransaction(func(tx TxRepository) error {
		current, err := tx.GetByID(id)
		if err != nil {
			return err
		}
		if err := validateManualProduct(current); err != nil {
			return err
		}
		if source != nil {
			if err := validateMappings(current, source, input.SKUMappings); err != nil {
				return err
			}
		}
		existing := s.configFor(current)
		if sameSource(existing, Config{SourceURL: input.SourceURL, SourceProductSlug: input.SourceProductSlug, SKUMappings: input.SKUMappings, LastSyncedAt: existing.LastSyncedAt}) {
			return nil
		}
		return tx.SetSource(id, input.SourceURL, input.SourceProductSlug, input.SKUMappings)
	}); err != nil {
		return Config{}, err
	}
	return s.GetConfig(id)
}

func (s *Service) Sync(ctx context.Context, id uint) (Config, error) {
	product, err := s.repository.GetByID(id)
	if err != nil {
		return Config{}, err
	}
	if err := validateManualProduct(product); err != nil {
		return Config{}, err
	}
	if !validSlug(product.StockSourceSlug) {
		return Config{}, ErrInvalidConfig
	}
	before := s.configFor(product)
	sourceURL, err := NormalizeSourceURL(before.SourceURL)
	if err != nil {
		return Config{}, err
	}
	source, err := s.gateway.GetProduct(ctx, sourceURL, product.StockSourceSlug)
	if err != nil && !errors.Is(err, ErrSourceNotFound) {
		return Config{}, err
	}
	if errors.Is(err, ErrSourceNotFound) {
		source = nil
	}
	if err := s.repository.WithinTransaction(func(tx TxRepository) error {
		current, err := tx.GetByID(id)
		if err != nil {
			return err
		}
		if err := validateManualProduct(current); err != nil {
			return err
		}
		if !sameSource(before, s.configFor(current)) {
			return ErrConfigChanged
		}
		stocks, err := sourceStocks(current, source)
		if err != nil {
			return err
		}
		return tx.SetStock(id, stocks, time.Now())
	}); err != nil {
		return Config{}, err
	}
	return s.GetConfig(id)
}

func (s *Service) ConvertToManual(id uint) error {
	return s.repository.WithinTransaction(func(tx TxRepository) error {
		product, err := tx.GetByID(id)
		if err != nil {
			return err
		}
		if product == nil {
			return ErrNotFound
		}
		if product.IsMapped || product.FulfillmentType == constants.FulfillmentTypeUpstream {
			return ErrMappedProduct
		}
		return tx.SetManualDelivery(id)
	})
}

func (s *Service) configFor(product *productdomain.Product) Config {
	sourceURL := product.StockSourceURL
	if product.StockSourceSlug != "" && sourceURL == "" {
		sourceURL = s.legacySourceURL
	}
	if sourceURL != "" {
		if normalized, err := NormalizeSourceURL(sourceURL); err == nil {
			sourceURL = normalized
		}
	}
	config := Config{SourceURL: sourceURL, SourceProductSlug: product.StockSourceSlug, LastSyncedAt: product.StockSyncedAt, SKUMappings: []SKUMapping{}}
	for _, sku := range product.SKUs {
		if sku.StockSourceSKUID != 0 {
			config.SKUMappings = append(config.SKUMappings, SKUMapping{LocalSKUID: sku.ID, UpstreamSKUID: sku.StockSourceSKUID})
		}
	}
	return config
}

func validateManualProduct(product *productdomain.Product) error {
	if product == nil {
		return ErrNotFound
	}
	if product.IsMapped || product.FulfillmentType == constants.FulfillmentTypeUpstream {
		return ErrMappedProduct
	}
	if product.FulfillmentType != constants.FulfillmentTypeManual {
		return ErrManualRequired
	}
	return nil
}

func validSlug(slug string) bool {
	return slug != "" && len(slug) <= 255 && !strings.ContainsAny(slug, "/\\?#%") && slug != "." && slug != ".."
}

func validateMappings(product *productdomain.Product, source *SourceProduct, mappings []SKUMapping) error {
	local := make(map[uint]bool)
	for _, sku := range product.SKUs {
		if sku.IsActive {
			local[sku.ID] = true
		}
	}
	if len(local) == 0 || len(local) != len(mappings) {
		return ErrInvalidConfig
	}
	upstream := make(map[uint]bool)
	for _, sku := range source.SKUs {
		upstream[sku.ID] = true
	}
	used := make(map[uint]bool)
	for _, mapping := range mappings {
		if !local[mapping.LocalSKUID] || !upstream[mapping.UpstreamSKUID] || mapping.UpstreamSKUID == 0 || used[mapping.UpstreamSKUID] {
			return ErrInvalidConfig
		}
		delete(local, mapping.LocalSKUID)
		used[mapping.UpstreamSKUID] = true
	}
	return nil
}

func sameSource(before, after Config) bool {
	if before.SourceURL != after.SourceURL || before.SourceProductSlug != after.SourceProductSlug || len(before.SKUMappings) != len(after.SKUMappings) {
		return false
	}
	if (before.LastSyncedAt == nil) != (after.LastSyncedAt == nil) || (before.LastSyncedAt != nil && !before.LastSyncedAt.Equal(*after.LastSyncedAt)) {
		return false
	}
	ids := make(map[uint]uint, len(before.SKUMappings))
	for _, mapping := range before.SKUMappings {
		ids[mapping.LocalSKUID] = mapping.UpstreamSKUID
	}
	for _, mapping := range after.SKUMappings {
		if ids[mapping.LocalSKUID] != mapping.UpstreamSKUID {
			return false
		}
	}
	return true
}

func sourceStocks(product *productdomain.Product, source *SourceProduct) (map[uint]int, error) {
	stocks := make(map[uint]int)
	upstream := make(map[uint]SourceSKU)
	used := make(map[uint]bool)
	if source != nil && source.IsActive {
		if source.Slug != product.StockSourceSlug {
			return nil, ErrSourceUnavailable
		}
		for _, sku := range source.SKUs {
			upstream[sku.ID] = sku
		}
	}
	for _, local := range product.SKUs {
		if !local.IsActive {
			continue
		}
		if local.StockSourceSKUID == 0 {
			return nil, ErrInvalidConfig
		}
		if used[local.StockSourceSKUID] {
			return nil, ErrInvalidConfig
		}
		used[local.StockSourceSKUID] = true
		remote, exists := upstream[local.StockSourceSKUID]
		if !exists || !remote.IsActive {
			stocks[local.ID] = 0
			continue
		}
		if remote.Available == nil {
			return nil, ErrStockHidden
		}
		if remote.QuantityHidden && *remote.Available > 0 {
			return nil, ErrStockHidden
		}
		if *remote.Available < constants.ManualStockUnlimited {
			return nil, ErrSourceUnavailable
		}
		if *remote.Available == constants.ManualStockUnlimited && local.ManualStockLocked > 0 {
			return nil, ErrStockBusy
		}
		stocks[local.ID] = *remote.Available
	}
	if len(stocks) == 0 {
		return nil, ErrInvalidConfig
	}
	return stocks, nil
}
