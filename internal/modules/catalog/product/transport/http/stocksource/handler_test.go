package stocksourcehttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	"github.com/stretchr/testify/require"

	"github.com/gin-gonic/gin"
)

type stockSourceCommandsStub struct {
	converted []uint
	saveCalls int
	sourceURL string
	listErr   error
}

func (s *stockSourceCommandsStub) ListSourceProducts(_ context.Context, sourceURL string) ([]stocksource.SourceProduct, error) {
	s.sourceURL = sourceURL
	return []stocksource.SourceProduct{}, s.listErr
}

func (s *stockSourceCommandsStub) GetConfig(uint) (stocksource.Config, error) {
	return stocksource.Config{}, nil
}

func (s *stockSourceCommandsStub) SaveConfig(context.Context, uint, stocksource.ConfigInput) (stocksource.Config, error) {
	s.saveCalls++
	return stocksource.Config{}, nil
}

func (s *stockSourceCommandsStub) Sync(context.Context, uint) (stocksource.Config, error) {
	return stocksource.Config{}, stocksource.ErrStockHidden
}

func (s *stockSourceCommandsStub) ConvertToManual(id uint) error {
	s.converted = append(s.converted, id)
	if id == 2 {
		return stocksource.ErrMappedProduct
	}
	return nil
}

func stockSourceRequest(t *testing.T, stub *stockSourceCommandsStub, method, path, body, locale string) map[string]interface{} {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin"), NewStockSourceHandler(stub))
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Language", locale)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	return payload
}

func TestStockSourceBatchReportsPartialFailureAndDeduplicates(t *testing.T) {
	stub := &stockSourceCommandsStub{}
	payload := stockSourceRequest(t, stub, http.MethodPost, "/admin/products/batch-manual-delivery", `{"ids":[1,2,1]}`, "en-US")
	require.Equal(t, float64(0), payload["status_code"])
	data := payload["data"].(map[string]interface{})
	require.Equal(t, float64(1), data["success_count"])
	require.Equal(t, float64(1), data["failed_count"])
	require.Equal(t, []uint{1, 2}, stub.converted)
	results := data["results"].([]interface{})
	require.True(t, results[0].(map[string]interface{})["success"].(bool))
	failure := results[1].(map[string]interface{})
	require.False(t, failure["success"].(bool))
	require.Contains(t, failure["message"], "automatic product mapping")
}

func TestStockSourceListUsesConfiguredSite(t *testing.T) {
	stub := &stockSourceCommandsStub{}
	payload := stockSourceRequest(t, stub, http.MethodGet, "/admin/stock-source-products?source_url=https%3A%2F%2Fsupplier.example%2Fshop", "", "en-US")
	require.Equal(t, float64(0), payload["status_code"])
	require.Equal(t, "https://supplier.example/shop", stub.sourceURL)
}

func TestStockSourceInvalidURLReturnsLocalizedError(t *testing.T) {
	for locale, expected := range map[string]string{
		"zh-CN": "公网",
		"zh-TW": "公網",
		"en-US": "public",
	} {
		t.Run(locale, func(t *testing.T) {
			stub := &stockSourceCommandsStub{listErr: stocksource.ErrInvalidSourceURL}
			payload := stockSourceRequest(t, stub, http.MethodGet, "/admin/stock-source-products?source_url=http%3A%2F%2F127.0.0.1", "", locale)
			require.Equal(t, float64(400), payload["status_code"])
			require.Contains(t, payload["msg"], expected)
		})
	}
}

func TestStockSourceRejectsInvalidBatchWithoutMutations(t *testing.T) {
	for _, body := range []string{`{"ids":[]}`, `{"ids":[0]}`, `{"ids":[-1]}`, `{"ids":null}`} {
		t.Run(body, func(t *testing.T) {
			stub := &stockSourceCommandsStub{}
			payload := stockSourceRequest(t, stub, http.MethodPost, "/admin/products/batch-manual-delivery", body, "en-US")
			require.Equal(t, float64(400), payload["status_code"])
			require.Empty(t, stub.converted)
		})
	}
}

func TestStockSourceRejectsInvalidProductIDBeforeSaving(t *testing.T) {
	stub := &stockSourceCommandsStub{}
	payload := stockSourceRequest(t, stub, http.MethodPut, "/admin/products/0/stock-source", `{}`, "en-US")
	require.Equal(t, float64(400), payload["status_code"])
	require.Zero(t, stub.saveCalls)
}

func TestStockSourceHiddenQuantityReturnsActionableLocalizedError(t *testing.T) {
	for locale, expected := range map[string]string{
		"zh-CN": "原库存已保留",
		"zh-TW": "原庫存已保留",
		"en-US": "existing stock was preserved",
	} {
		t.Run(locale, func(t *testing.T) {
			payload := stockSourceRequest(t, &stockSourceCommandsStub{}, http.MethodPost, "/admin/products/1/sync-stock", `{}`, locale)
			require.Equal(t, float64(400), payload["status_code"])
			require.Contains(t, payload["msg"], expected)
		})
	}
}

func TestStockSourceErrorDoesNotExposeUpstreamResponse(t *testing.T) {
	_, key := stockSourceError(errors.New("sensitive upstream body"))
	require.Equal(t, "error.stock_source_failed", key)
}
