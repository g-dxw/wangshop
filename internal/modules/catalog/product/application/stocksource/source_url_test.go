package stocksource

import (
	"errors"
	"testing"
)

func TestNormalizeSourceURL(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"https://EXAMPLE.com/", "https://example.com"},
		{" HTTP://Example.com:80/shop/ ", "http://example.com/shop"},
		{"https://example.com:443/shop/", "https://example.com/shop"},
		{"https://example.com.:8443/shop//store/", "https://example.com:8443/shop/store"},
		{"https://example.com/%E5%BA%97%E9%93%BA/", "https://example.com/%E5%BA%97%E9%93%BA"},
		{"https://8.8.8.8/", "https://8.8.8.8"},
		{"https://[2606:4700:4700::1111]:8443/shop/", "https://[2606:4700:4700::1111]:8443/shop"},
	} {
		t.Run(test.input, func(t *testing.T) {
			got, err := NormalizeSourceURL(test.input)
			if err != nil || got != test.want {
				t.Fatalf("got %q, %v want %q", got, err, test.want)
			}
		})
	}
}

func TestNormalizeSourceURLRejectsUnsafeAndAmbiguousAddresses(t *testing.T) {
	for _, input := range []string{
		"", "example.com", "/shop", "//example.com", "ftp://example.com", "https:example.com",
		"https://user:password@example.com", "https://example.com?x=1", "https://example.com?", "https://example.com#fragment", "https://example.com#",
		"https://example.com\\@other.example", "https://example.com/%5cprivate", "https://example.com/a%2Fb", "https://example.com/%00",
		"https://example.com/./shop", "https://example.com/shop/../admin", "https://example.com/%2e%2e/private",
		"http://127.0.0.1", "http://127.1", "http://2130706433", "http://10.0.0.1", "http://172.16.0.1", "http://192.168.1.1", "http://169.254.169.254", "http://0.0.0.0",
		"http://[::1]", "http://[::]", "http://[fd00::1]", "http://[fe80::1]", "http://[::ffff:127.0.0.1]", "http://[2606:4700:4700::1111%25eth0]",
		"http://localhost", "http://shop.localhost", "http://224.0.0.1", "http://255.255.255.255",
		"https://example.com:0", "https://example.com:65536", "https://example.com:abc", "https://example.com:", "https://-example.com", "https://example..com",
	} {
		t.Run(input, func(t *testing.T) {
			if got, err := NormalizeSourceURL(input); !errors.Is(err, ErrInvalidSourceURL) {
				t.Fatalf("unsafe source URL accepted: %q => %q, %v", input, got, err)
			}
		})
	}
}
