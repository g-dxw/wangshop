package publicstock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

const (
	responseLimit = 8 << 20
	pageLimit     = 50
	pageSize      = 100
)

type Gateway struct {
	client *http.Client
}

var _ stocksource.Gateway = (*Gateway)(nil)

func NewGateway() *Gateway {
	return &Gateway{client: newSafeHTTPClient()}
}

type rawSKU struct {
	ID                  uint         `json:"id"`
	SKUCode             string       `json:"sku_code"`
	SpecValues          jsonmap.JSON `json:"spec_values"`
	ManualStockTotal    *int         `json:"manual_stock_total"`
	AutoStockAvailable  *int         `json:"auto_stock_available"`
	StockStatus         string       `json:"stock_status"`
	StockDisplayMode    string       `json:"stock_display_mode"`
	StockQuantityHidden bool         `json:"stock_quantity_hidden"`
	IsSoldOut           bool         `json:"is_sold_out"`
	IsActive            *bool        `json:"is_active"`
}

type rawProduct struct {
	ID                  uint         `json:"id"`
	Slug                string       `json:"slug"`
	Title               jsonmap.JSON `json:"title"`
	FulfillmentType     string       `json:"fulfillment_type"`
	StockDisplayMode    string       `json:"stock_display_mode"`
	StockQuantityHidden bool         `json:"stock_quantity_hidden"`
	IsActive            *bool        `json:"is_active"`
	SKUs                []rawSKU     `json:"skus"`
}

type envelope struct {
	StatusCode *int            `json:"status_code"`
	Code       *int            `json:"code"`
	Msg        string          `json:"msg"`
	Data       json.RawMessage `json:"data"`
	Pagination struct {
		Page      int `json:"page"`
		TotalPage int `json:"total_page"`
	} `json:"pagination"`
}

func (g *Gateway) ListProducts(ctx context.Context, sourceURL string) ([]stocksource.SourceProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	products := []stocksource.SourceProduct{}
	seen := make(map[uint]bool)
	for page := 1; page <= pageLimit; page++ {
		response, err := g.get(ctx, sourceURL, fmt.Sprintf("/api/v1/public/products?page=%d&page_size=%d", page, pageSize))
		if err != nil {
			return nil, err
		}
		var items []rawProduct
		if err := json.Unmarshal(response.Data, &items); err != nil || items == nil {
			return nil, stocksource.ErrSourceUnavailable
		}
		for _, item := range items {
			if !validProduct(item) || seen[item.ID] {
				return nil, stocksource.ErrSourceUnavailable
			}
			seen[item.ID] = true
			products = append(products, normalizeProduct(item))
		}
		if response.Pagination.TotalPage > 0 {
			if response.Pagination.TotalPage > pageLimit || response.Pagination.Page != page {
				return nil, stocksource.ErrSourceUnavailable
			}
			if page >= response.Pagination.TotalPage {
				return products, nil
			}
		} else if len(items) < pageSize {
			return products, nil
		}
	}
	return nil, stocksource.ErrSourceUnavailable
}

func (g *Gateway) GetProduct(ctx context.Context, sourceURL, slug string) (*stocksource.SourceProduct, error) {
	if slug == "" || len(slug) > 255 || strings.ContainsAny(slug, "/\\?#%") || slug == "." || slug == ".." {
		return nil, stocksource.ErrInvalidConfig
	}
	response, err := g.get(ctx, sourceURL, "/api/v1/public/products/"+url.PathEscape(slug))
	if err != nil {
		return nil, err
	}
	var item rawProduct
	if err := json.Unmarshal(response.Data, &item); err != nil || !validProduct(item) || item.Slug != slug {
		return nil, stocksource.ErrSourceUnavailable
	}
	product := normalizeProduct(item)
	return &product, nil
}

func (g *Gateway) get(ctx context.Context, sourceURL, path string) (*envelope, error) {
	sourceURL, err := stocksource.NormalizeSourceURL(sourceURL)
	if err != nil {
		return nil, err
	}
	baseURL, err := url.Parse(sourceURL)
	if err != nil {
		return nil, stocksource.ErrInvalidSourceURL
	}
	if ip := net.ParseIP(baseURL.Hostname()); ip != nil && !isPublicIP(ip) {
		return nil, stocksource.ErrInvalidSourceURL
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL+path, nil)
	if err != nil {
		return nil, stocksource.ErrSourceUnavailable
	}
	request.Header.Set("Accept", "application/json")
	response, err := g.client.Do(request)
	if err != nil {
		if errors.Is(err, stocksource.ErrInvalidSourceURL) {
			return nil, stocksource.ErrInvalidSourceURL
		}
		return nil, fmt.Errorf("%w: %v", stocksource.ErrSourceUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNotFound {
		return nil, stocksource.ErrSourceUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, responseLimit+1))
	if err != nil || len(body) > responseLimit {
		return nil, stocksource.ErrSourceUnavailable
	}
	var result envelope
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, stocksource.ErrSourceUnavailable
	}
	if result.StatusCode == nil || (result.Code != nil && *result.Code != 0) {
		return nil, stocksource.ErrSourceUnavailable
	}
	if *result.StatusCode == http.StatusNotFound {
		return nil, stocksource.ErrSourceNotFound
	}
	if response.StatusCode != http.StatusOK || *result.StatusCode != 0 || len(result.Data) == 0 || string(result.Data) == "null" {
		return nil, stocksource.ErrSourceUnavailable
	}
	return &result, nil
}

func normalizeProduct(raw rawProduct) stocksource.SourceProduct {
	product := stocksource.SourceProduct{ID: raw.ID, Slug: raw.Slug, Title: raw.Title, IsActive: raw.IsActive == nil || *raw.IsActive, SKUs: []stocksource.SourceSKU{}}
	for _, item := range raw.SKUs {
		hidden := raw.StockQuantityHidden || item.StockQuantityHidden || nonExactMode(raw.StockDisplayMode) || nonExactMode(item.StockDisplayMode)
		active := item.IsActive != nil && *item.IsActive
		sku := stocksource.SourceSKU{ID: item.ID, SKUCode: item.SKUCode, SpecValues: item.SpecValues, IsActive: active, StockStatus: item.StockStatus, QuantityHidden: hidden}
		switch {
		case !product.IsActive || !active || item.IsSoldOut || item.StockStatus == constants.ProductStockStatusOutOfStock:
			sku.Available = intPointer(0)
		case item.StockStatus == constants.ProductStockStatusUnlimited:
			sku.Available = intPointer(constants.ManualStockUnlimited)
		case !hidden && raw.FulfillmentType == constants.FulfillmentTypeAuto:
			sku.Available = item.AutoStockAvailable
		case !hidden && raw.FulfillmentType == constants.FulfillmentTypeManual:
			sku.Available = item.ManualStockTotal
		}
		if sku.Available != nil && *sku.Available < constants.ManualStockUnlimited {
			sku.Available = nil
		}
		product.SKUs = append(product.SKUs, sku)
	}
	return product
}

func validProduct(raw rawProduct) bool {
	if raw.ID == 0 || raw.Slug == "" || raw.SKUs == nil {
		return false
	}
	if raw.FulfillmentType != constants.FulfillmentTypeManual && raw.FulfillmentType != constants.FulfillmentTypeAuto {
		return false
	}
	seen := make(map[uint]bool, len(raw.SKUs))
	for _, sku := range raw.SKUs {
		if sku.ID == 0 || sku.IsActive == nil || seen[sku.ID] {
			return false
		}
		seen[sku.ID] = true
	}
	return true
}

func nonExactMode(mode string) bool {
	return mode != "" && mode != constants.ProductStockDisplayExact
}

func intPointer(value int) *int {
	return &value
}
