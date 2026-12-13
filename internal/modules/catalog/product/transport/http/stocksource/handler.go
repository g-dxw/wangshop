package stocksourcehttp

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/dujiao-next/internal/i18n"
	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// StockSourceCommands keeps manual stock references separate from automatic procurement.
type StockSourceCommands interface {
	ListSourceProducts(context.Context, string) ([]stocksource.SourceProduct, error)
	GetConfig(uint) (stocksource.Config, error)
	SaveConfig(context.Context, uint, stocksource.ConfigInput) (stocksource.Config, error)
	Sync(context.Context, uint) (stocksource.Config, error)
	ConvertToManual(uint) error
}

type StockSourceHandler struct {
	service StockSourceCommands
}

func NewStockSourceHandler(service StockSourceCommands) *StockSourceHandler {
	if service == nil {
		panic("catalog stock source handler: service is nil")
	}
	return &StockSourceHandler{service: service}
}

func stockSourceError(err error) (int, string) {
	switch {
	case errors.Is(err, stocksource.ErrNotFound):
		return response.CodeNotFound, "error.product_not_found"
	case errors.Is(err, stocksource.ErrMappedProduct):
		return response.CodeBadRequest, "error.stock_source_mapped_product"
	case errors.Is(err, stocksource.ErrManualRequired):
		return response.CodeBadRequest, "error.stock_source_manual_required"
	case errors.Is(err, stocksource.ErrInvalidSourceURL):
		return response.CodeBadRequest, "error.stock_source_invalid_url"
	case errors.Is(err, stocksource.ErrInvalidConfig):
		return response.CodeBadRequest, "error.stock_source_invalid_config"
	case errors.Is(err, stocksource.ErrSourceNotFound):
		return response.CodeBadRequest, "error.stock_source_not_found"
	case errors.Is(err, stocksource.ErrStockHidden):
		return response.CodeBadRequest, "error.stock_source_hidden"
	case errors.Is(err, stocksource.ErrStockBusy):
		return response.CodeBadRequest, "error.stock_source_busy"
	case errors.Is(err, stocksource.ErrConfigChanged):
		return response.CodeBadRequest, "error.stock_source_changed"
	case errors.Is(err, stocksource.ErrSourceUnavailable), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return response.CodeInternal, "error.stock_source_unavailable"
	default:
		return response.CodeInternal, "error.stock_source_failed"
	}
}

func respondStockSourceError(c *gin.Context, err error) {
	code, key := stockSourceError(err)
	ginutil.RespondError(c, code, key, err)
}

func stockSourceProductID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return 0, false
	}
	return uint(id), true
}

func (h *StockSourceHandler) ListSourceProducts(c *gin.Context) {
	products, err := h.service.ListSourceProducts(c.Request.Context(), c.Query("source_url"))
	if err != nil {
		respondStockSourceError(c, err)
		return
	}
	response.Success(c, products)
}

func (h *StockSourceHandler) GetConfig(c *gin.Context) {
	id, ok := stockSourceProductID(c)
	if !ok {
		return
	}
	config, err := h.service.GetConfig(id)
	if err != nil {
		respondStockSourceError(c, err)
		return
	}
	response.Success(c, config)
}

func (h *StockSourceHandler) SaveConfig(c *gin.Context) {
	id, ok := stockSourceProductID(c)
	if !ok {
		return
	}
	var input stocksource.ConfigInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	config, err := h.service.SaveConfig(c.Request.Context(), id, input)
	if err != nil {
		respondStockSourceError(c, err)
		return
	}
	response.Success(c, config)
}

func (h *StockSourceHandler) Sync(c *gin.Context) {
	id, ok := stockSourceProductID(c)
	if !ok {
		return
	}
	config, err := h.service.Sync(c.Request.Context(), id)
	if err != nil {
		respondStockSourceError(c, err)
		return
	}
	response.Success(c, config)
}

type stockSourceBatchRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1,max=500,dive,gt=0"`
}

type stockSourceBatchItem struct {
	ID      uint   `json:"id"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

func (h *StockSourceHandler) BatchSync(c *gin.Context) {
	h.batch(c, true)
}

func (h *StockSourceHandler) BatchManualDelivery(c *gin.Context) {
	h.batch(c, false)
}

func (h *StockSourceHandler) batch(c *gin.Context, syncStock bool) {
	var input stockSourceBatchRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	ids := make([]uint, 0, len(input.IDs))
	seen := make(map[uint]bool, len(input.IDs))
	for _, id := range input.IDs {
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	locale := i18n.ResolveLocale(c)
	results := make([]stockSourceBatchItem, len(ids))
	ctx, cancel := context.WithTimeout(c.Request.Context(), 50*time.Second)
	defer cancel()
	// Bound outbound requests; stores still serialize SQLite write transactions.
	workers := 1
	if syncStock {
		workers = 3
	}
	jobs := make(chan int)
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for index := range jobs {
				id := ids[index]
				err := ctx.Err()
				if err == nil {
					if syncStock {
						_, err = h.service.Sync(ctx, id)
					} else {
						err = h.service.ConvertToManual(id)
					}
				}
				results[index] = stockSourceBatchItem{ID: id, Success: err == nil}
				if err != nil {
					_, key := stockSourceError(err)
					results[index].Message = i18n.T(locale, key)
				}
			}
		}()
	}
	for index := range ids {
		jobs <- index
	}
	close(jobs)
	group.Wait()
	successCount := 0
	for _, item := range results {
		if item.Success {
			successCount++
		}
	}
	response.Success(c, gin.H{
		"success_count": successCount,
		"failed_count":  len(ids) - successCount,
		"results":       results,
	})
}
