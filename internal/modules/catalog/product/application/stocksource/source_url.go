package stocksource

import (
	"net"
	"net/netip"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// NormalizeSourceURL validates a public HTTP origin and an optional deployment
// path. DNS and connection-time address checks belong to the gateway.
func NormalizeSourceURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 2048 || strings.ContainsAny(value, "\\#\r\n\t") {
		return "", ErrInvalidSourceURL
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Opaque != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawFragment != "" {
		return "", ErrInvalidSourceURL
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrInvalidSourceURL
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" || strings.ContainsAny(parsed.Path, "\\\r\n\t") {
		return "", ErrInvalidSourceURL
	}
	escapedPath := strings.ToLower(parsed.EscapedPath())
	if strings.Contains(escapedPath, "%2f") || strings.Contains(escapedPath, "%5c") {
		return "", ErrInvalidSourceURL
	}
	for _, part := range strings.Split(parsed.Path, "/") {
		if part == "." || part == ".." {
			return "", ErrInvalidSourceURL
		}
	}
	for _, character := range parsed.Path {
		if character < 32 || character == 127 {
			return "", ErrInvalidSourceURL
		}
	}
	if address, err := netip.ParseAddr(host); err == nil {
		address = address.Unmap()
		if address.Zone() != "" || !address.IsGlobalUnicast() || address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() {
			return "", ErrInvalidSourceURL
		}
		host = address.String()
	} else if !validSourceHostname(host) {
		return "", ErrInvalidSourceURL
	}
	port := parsed.Port()
	if strings.HasSuffix(parsed.Host, ":") {
		return "", ErrInvalidSourceURL
	}
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number <= 0 || number > 65535 {
			return "", ErrInvalidSourceURL
		}
		port = strconv.Itoa(number)
		if (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
			port = ""
		}
	}
	if port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		parsed.Host = "[" + host + "]"
	} else {
		parsed.Host = host
	}
	parsed.Path = strings.TrimSuffix(path.Clean("/"+strings.TrimPrefix(parsed.Path, "/")), "/")
	parsed.RawPath = ""
	return parsed.String(), nil
}

func validSourceHostname(host string) bool {
	if len(host) > 253 || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	hasLetter := false
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, letter := range label {
			if letter >= 'a' && letter <= 'z' {
				hasLetter = true
				continue
			}
			if (letter < '0' || letter > '9') && letter != '-' {
				return false
			}
		}
	}
	return hasLetter
}
