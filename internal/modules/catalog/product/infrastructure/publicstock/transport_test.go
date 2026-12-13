package publicstock

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/dujiao-next/internal/modules/catalog/product/application/stocksource"
)

type resolverFunc func(context.Context, string) ([]net.IPAddr, error)

func (f resolverFunc) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	return f(ctx, host)
}

func TestSafeDialRejectsUnsafeDNSAnswersBeforeConnecting(t *testing.T) {
	for _, test := range []struct {
		name      string
		addresses []net.IPAddr
	}{
		{name: "empty"},
		{name: "loopback", addresses: []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}},
		{name: "private", addresses: []net.IPAddr{{IP: net.ParseIP("10.0.0.1")}}},
		{name: "metadata", addresses: []net.IPAddr{{IP: net.ParseIP("169.254.169.254")}}},
		{name: "carrier NAT metadata", addresses: []net.IPAddr{{IP: net.ParseIP("100.100.100.200")}}},
		{name: "mixed", addresses: []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("192.168.0.1")}}},
		{name: "IPv6 local", addresses: []net.IPAddr{{IP: net.ParseIP("fc00::1")}}},
		{name: "IPv6 zone", addresses: []net.IPAddr{{IP: net.ParseIP("2606:4700:4700::1111"), Zone: "eth0"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			resolver := resolverFunc(func(_ context.Context, host string) ([]net.IPAddr, error) {
				if host != "upstream.example" {
					t.Fatalf("unexpected DNS lookup: %q", host)
				}
				return test.addresses, nil
			})
			dialCalls := 0
			gateway := NewGateway()
			gateway.client.Transport = &http.Transport{DialContext: safeDialContext(resolver, func(context.Context, string, string) (net.Conn, error) {
				dialCalls++
				return nil, errors.New("must not connect")
			})}
			_, err := gateway.GetProduct(context.Background(), "http://upstream.example", "source")
			if !errors.Is(err, stocksource.ErrInvalidSourceURL) || errors.Is(err, stocksource.ErrSourceNotFound) || dialCalls != 0 {
				t.Fatalf("unsafe DNS result reached a connection or cleared stock: calls=%d err=%v", dialCalls, err)
			}
		})
	}
}

func TestSafeDialUsesCheckedAddressesWithoutResolvingAgain(t *testing.T) {
	lookups := 0
	resolver := resolverFunc(func(_ context.Context, host string) ([]net.IPAddr, error) {
		lookups++
		if host != "upstream.example" {
			t.Fatalf("unexpected DNS lookup: %q", host)
		}
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("2606:4700:4700::1111")}}, nil
	})
	wantConn, peer := net.Pipe()
	defer wantConn.Close()
	defer peer.Close()
	var attempts []string
	dial := safeDialContext(resolver, func(_ context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" {
			t.Fatalf("unexpected network: %q", network)
		}
		attempts = append(attempts, address)
		if len(attempts) == 1 {
			return nil, errors.New("first address unreachable")
		}
		return wantConn, nil
	})
	conn, err := dial(context.Background(), "tcp", "upstream.example:443")
	if err != nil || conn != wantConn || lookups != 1 || len(attempts) != 2 || attempts[0] != "93.184.216.34:443" || attempts[1] != "[2606:4700:4700::1111]:443" {
		t.Fatalf("hostname was resolved or dialed again: attempts=%v lookups=%d conn=%v err=%v", attempts, lookups, conn, err)
	}
}

func TestSafeDialDNSFailureIsUnavailableRatherThanNotFound(t *testing.T) {
	gateway := NewGateway()
	gateway.client.Transport = &http.Transport{DialContext: safeDialContext(resolverFunc(func(context.Context, string) ([]net.IPAddr, error) {
		return nil, errors.New("DNS unavailable")
	}), func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("unexpected connection")
		return nil, nil
	})}
	_, err := gateway.GetProduct(context.Background(), "http://upstream.example", "source")
	if !errors.Is(err, stocksource.ErrSourceUnavailable) || errors.Is(err, stocksource.ErrSourceNotFound) {
		t.Fatalf("DNS failure must not clear stock: %v", err)
	}
}

func TestPublicIPRejectsLocalReservedAndTransitionRanges(t *testing.T) {
	for _, value := range []string{
		"0.0.0.0", "0.1.2.3", "10.0.0.1", "100.64.0.1", "100.127.255.255", "127.0.0.1",
		"169.254.169.254", "172.16.0.1", "192.0.0.8", "192.0.2.1", "192.88.99.1", "192.168.0.1",
		"198.18.0.1", "198.51.100.1", "203.0.113.1", "224.0.0.1", "240.0.0.1", "255.255.255.255", "168.63.129.16",
		"::", "::1", "::2", "::ffff:127.0.0.1", "fc00::1", "fe80::1", "ff02::1", "64:ff9b::a00:1",
		"2001::1", "2001:db8::1", "2002:7f00:1::", "3fff::1",
	} {
		if isPublicIP(net.ParseIP(value)) {
			t.Errorf("unsafe address accepted: %s", value)
		}
	}
	if isPublicIP(nil) {
		t.Error("nil IP accepted")
	}
	for _, value := range []string{"93.184.216.34", "1.1.1.1", "100.128.0.1", "2606:4700:4700::1111", "::ffff:1.1.1.1"} {
		if !isPublicIP(net.ParseIP(value)) {
			t.Errorf("public address rejected: %s", value)
		}
	}
}

func TestSafeClientDisablesProxyAndKeepsTLSVerification(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:8080")
	client := newSafeHTTPClient()
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil || transport.DialContext == nil || client.Timeout <= 0 || transport.TLSHandshakeTimeout <= 0 || transport.ResponseHeaderTimeout <= 0 {
		t.Fatalf("stock source transport lacks connection protections: %#v", transport)
	}
	if transport.TLSClientConfig != nil && transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS certificate verification is disabled")
	}
}
