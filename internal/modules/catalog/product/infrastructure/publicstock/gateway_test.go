package publicstock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
)

const testSourceURL = "https://supplier.example"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func gatewayWithResponse(body string, status int) *Gateway {
	gateway := NewGateway()
	gateway.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Scheme != "https" || request.URL.Host != "supplier.example" || request.Method != http.MethodGet {
			return nil, fmt.Errorf("unexpected request target: %s", request.URL)
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	return gateway
}

func productBody(sku string) string {
	return `{"status_code":0,"msg":"success","data":{"id":1,"slug":"source","title":{"zh-CN":"source title"},"fulfillment_type":"manual","stock_display_mode":"exact","skus":[` + sku + `]}}`
}

func TestGatewayReadsExactManualAndAutoQuantities(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want int
	}{
		{name: "manual", body: productBody(`{"id":11,"is_active":true,"manual_stock_total":15}`), want: 15},
		{name: "auto", body: strings.Replace(productBody(`{"id":11,"is_active":true,"auto_stock_available":8}`), `"fulfillment_type":"manual"`, `"fulfillment_type":"auto"`, 1), want: 8},
		{name: "unlimited", body: productBody(`{"id":11,"is_active":true,"stock_status":"unlimited","stock_quantity_hidden":true,"manual_stock_total":-1}`), want: -1},
		{name: "hidden sold out", body: productBody(`{"id":11,"is_active":true,"stock_status":"out_of_stock","stock_quantity_hidden":true,"manual_stock_total":0}`), want: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			product, err := gatewayWithResponse(test.body, 200).GetProduct(context.Background(), testSourceURL, "source")
			if err != nil {
				t.Fatal(err)
			}
			if !product.IsActive || len(product.SKUs) != 1 || product.SKUs[0].Available == nil || *product.SKUs[0].Available != test.want {
				t.Fatalf("unexpected normalized stock: %#v", product)
			}
		})
	}
}

func TestGatewayNeverTreatsMaskedOrMissingQuantitiesAsExact(t *testing.T) {
	for _, sku := range []string{
		`{"id":11,"is_active":true,"manual_stock_total":1,"stock_quantity_hidden":true,"stock_status":"in_stock"}`,
		`{"id":11,"is_active":true,"manual_stock_total":1,"stock_display_mode":"status"}`,
		`{"id":11,"is_active":true}`,
	} {
		product, err := gatewayWithResponse(productBody(sku), 200).GetProduct(context.Background(), testSourceURL, "source")
		if err != nil {
			t.Fatal(err)
		}
		if product.SKUs[0].Available != nil {
			t.Fatalf("masked or absent quantity was exposed as exact: %s", sku)
		}
	}
}

func TestGatewayRejectsMalformedResponsesAndAPIErrors(t *testing.T) {
	for _, body := range []string{
		`{}`,
		`{"status_code":0}`,
		`{"data":{"id":1,"slug":"source"}}`,
		`{"status_code":0,"data":{"id":1,"slug":"source","fulfillment_type":"manual"}}`,
		`{"status_code":500,"msg":"database unavailable","data":{}}`,
		`<html>bad gateway</html>`,
		productBody(`{"id":11,"manual_stock_total":0}`),
		strings.Replace(productBody(`{"id":11,"is_active":true,"manual_stock_total":15}`), `"fulfillment_type":"manual"`, `"fulfillment_type":"unexpected"`, 1),
	} {
		if _, err := gatewayWithResponse(body, 200).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) {
			t.Fatalf("response must be rejected without zeroing stock: %s: %v", body, err)
		}
	}
	if _, err := gatewayWithResponse(`{"status_code":404,"msg":"missing"}`, 200).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceNotFound) {
		t.Fatalf("business not found response not recognized: %v", err)
	}
}

func TestGatewayRestrictsPathsRedirectsBodiesAndPagination(t *testing.T) {
	for _, slug := range []string{"../source", "https://other.example", "%2Fadmin", "source?x=1", ".."} {
		if _, err := NewGateway().GetProduct(context.Background(), testSourceURL, slug); !errors.Is(err, stocksource.ErrInvalidConfig) {
			t.Fatalf("invalid slug accepted: %s %v", slug, err)
		}
	}
	gateway := NewGateway()
	calls := 0
	gateway.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"http://127.0.0.1/private"}}, Body: io.NopCloser(strings.NewReader("")), Request: request}, nil
	})
	if _, err := gateway.GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) || calls != 1 {
		t.Fatalf("redirect escaped the configured upstream: calls=%d err=%v", calls, err)
	}
	if _, err := gatewayWithResponse(strings.Repeat("x", responseLimit+1), 200).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) {
		t.Fatalf("oversized response accepted: %v", err)
	}
	if _, err := gatewayWithResponse(`{"status_code":0,"data":[],"pagination":{"page":1,"total_page":51}}`, 200).ListProducts(context.Background(), testSourceURL); !errors.Is(err, stocksource.ErrSourceUnavailable) {
		t.Fatalf("pagination upper bound ignored: %v", err)
	}
}

func TestGatewayReadsAllProductPages(t *testing.T) {
	gateway := NewGateway()
	pages := 0
	gateway.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		pages++
		body := fmt.Sprintf(`{"status_code":0,"data":[{"id":%d,"slug":"source%d","fulfillment_type":"manual","skus":[]}],"pagination":{"page":%d,"total_page":2}}`, pages, pages, pages)
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	products, err := gateway.ListProducts(context.Background(), testSourceURL)
	if err != nil || len(products) != 2 || pages != 2 {
		t.Fatalf("list pagination: products=%#v pages=%d err=%v", products, pages, err)
	}
}

func TestGatewayUsesEachConfiguredSourceAndDeploymentPath(t *testing.T) {
	gateway := NewGateway()
	var requests []string
	gateway.client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests = append(requests, request.URL.String())
		body := productBody(`{"id":11,"is_active":true,"manual_stock_total":15}`)
		if request.URL.Query().Get("page") != "" {
			body = `{"status_code":0,"data":[],"pagination":{"page":1,"total_page":1}}`
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	for _, sourceURL := range []string{"HTTPS://FIRST.EXAMPLE:443/shop/", "http://second.example:8080/store/front/"} {
		if _, err := gateway.ListProducts(context.Background(), sourceURL); err != nil {
			t.Fatal(err)
		}
		if _, err := gateway.GetProduct(context.Background(), sourceURL, "source"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := gateway.GetProduct(context.Background(), "https://first.example/shop", "source"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"https://first.example/shop/api/v1/public/products?page=1&page_size=100",
		"https://first.example/shop/api/v1/public/products/source",
		"http://second.example:8080/store/front/api/v1/public/products?page=1&page_size=100",
		"http://second.example:8080/store/front/api/v1/public/products/source",
		"https://first.example/shop/api/v1/public/products/source",
	}
	if fmt.Sprint(requests) != fmt.Sprint(want) {
		t.Fatalf("source targets leaked or deployment path lost: got %v want %v", requests, want)
	}
}

func TestGatewayRejectsInvalidAndPrivateSourceURLsWithoutRequests(t *testing.T) {
	gateway := NewGateway()
	calls := 0
	gateway.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("must not reach transport")
	})
	for _, sourceURL := range []string{
		"", "file:///etc/passwd", "https://user:pass@example.com", "http://localhost",
		"http://127.0.0.1", "http://10.0.0.1", "http://169.254.169.254", "http://100.100.100.200",
		"http://0.1.2.3", "http://198.18.0.1", "http://192.0.2.1", "http://168.63.129.16",
		"http://[::1]", "http://[fe80::1]", "http://[fc00::1]", "http://[fe80::1%25eth0]",
		"http://[::ffff:127.0.0.1]", "http://[64:ff9b::a00:1]", "http://[2002:7f00:1::]",
	} {
		if _, err := gateway.GetProduct(context.Background(), sourceURL, "source"); !errors.Is(err, stocksource.ErrInvalidSourceURL) {
			t.Errorf("invalid or private source accepted: %q: %v", sourceURL, err)
		}
		if _, err := gateway.ListProducts(context.Background(), sourceURL); !errors.Is(err, stocksource.ErrInvalidSourceURL) {
			t.Errorf("invalid or private list source accepted: %q: %v", sourceURL, err)
		}
	}
	if calls != 0 {
		t.Fatalf("invalid source made %d requests", calls)
	}
}

func TestGatewayOnlyTreatsUpstreamNotFoundAsMissingProduct(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError} {
		if _, err := gatewayWithResponse(`{}`, status).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) || errors.Is(err, stocksource.ErrSourceNotFound) {
			t.Fatalf("HTTP %d must not clear inventory: %v", status, err)
		}
	}
	for _, body := range []string{
		``, `<html>404 Not Found</html>`, `{}`, `{"code":0}`,
		`{"status_code":0,"data":{}}`, `{"status_code":404,"code":500,"msg":"incompatible"}`,
	} {
		if _, err := gatewayWithResponse(body, http.StatusNotFound).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) || errors.Is(err, stocksource.ErrSourceNotFound) {
			t.Fatalf("unrecognized HTTP 404 must not clear inventory: body=%q err=%v", body, err)
		}
	}
	for _, body := range []string{`{"status_code":404,"msg":"missing"}`, `{"status_code":404,"code":0,"msg":"missing"}`} {
		if _, err := gatewayWithResponse(body, http.StatusNotFound).GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceNotFound) {
			t.Fatalf("Dujiao product-not-found HTTP 404 was not recognized: body=%q err=%v", body, err)
		}
	}
	gateway := NewGateway()
	gateway.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection failed")
	})
	if _, err := gateway.GetProduct(context.Background(), testSourceURL, "source"); !errors.Is(err, stocksource.ErrSourceUnavailable) || errors.Is(err, stocksource.ErrSourceNotFound) {
		t.Fatalf("network failure must not clear inventory: %v", err)
	}
}
