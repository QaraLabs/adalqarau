package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	RealIPHeader           = "X-Real-IP"
	ForwardedForHeader     = "X-Forwarded-For"
	ForwardedHeader        = "Forwarded"
	CloudflareConnectingIP = "CF-Connecting-IP"

	// IP mask sizes for CIDR notation.
	_ipv4MaskSize = 32  // IPv4 mask size
	_ipv6MaskSize = 128 // IPv6 mask size
)

type realIPContextKey struct{}

var _realIPKey = realIPContextKey{}

// RealIPConfig represents the configuration for real IP extraction.
type RealIPConfig struct {
	TrustedProxies []string // List of trusted proxy IP addresses or CIDR ranges
	IPHeaders      []string // List of headers to check for real IP (in order of preference)
}

// DefaultRealIPConfig returns a default configuration for real IP extraction.
func DefaultRealIPConfig() *RealIPConfig {
	return &RealIPConfig{
		TrustedProxies: []string{
			"127.0.0.1/8",    // Localhost
			"10.0.0.0/8",     // Private network
			"172.16.0.0/12",  // Private network
			"192.168.0.0/16", // Private network
			"::1/128",        // IPv6 localhost
			"fc00::/7",       // IPv6 private network
		},
		IPHeaders: []string{
			CloudflareConnectingIP, // Cloudflare
			RealIPHeader,           // X-Real-IP
			ForwardedForHeader,     // X-Forwarded-For
			ForwardedHeader,        // Forwarded (RFC 7239)
		},
	}
}

// ProductionRealIPConfig returns a production-ready real IP configuration.
func ProductionRealIPConfig(trustedProxies []string) *RealIPConfig {
	cfg := DefaultRealIPConfig()
	if len(trustedProxies) > 0 {
		cfg.TrustedProxies = trustedProxies
	}
	return cfg
}

// RealIPHTTPMiddleware extracts the real client IP from trusted proxies.
func RealIPHTTPMiddleware(cfg *RealIPConfig) func(http.Handler) http.Handler {
	const op = "middleware.RealIPHTTPMiddleware"

	if cfg == nil {
		cfg = DefaultRealIPConfig()
	}

	// Parse trusted proxy networks
	trustedNets := parseTrustedNetworks(cfg.TrustedProxies)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			realIP := extractRealIPFromRequest(r, cfg, trustedNets)

			// Add real IP to context
			ctx = context.WithValue(ctx, _realIPKey, realIP)

			// Set X-Real-IP header for downstream services
			r.Header.Set(RealIPHeader, realIP)

			logger.Debug(ctx, "Real IP extracted",
				slog.String("operation", op),
				slog.String("real_ip", realIP),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("x_forwarded_for", r.Header.Get(ForwardedForHeader)))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractRealIPFromRequest extracts the real client IP from the request.
func extractRealIPFromRequest(r *http.Request, cfg *RealIPConfig, trustedNets []*net.IPNet) string {
	// Get the remote address
	remoteAddr := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		remoteAddr = host
	}

	// Check if the request comes from a trusted proxy
	remoteIP := net.ParseIP(remoteAddr)
	if remoteIP == nil || !isTrustedProxy(remoteIP, trustedNets) {
		// Not from a trusted proxy, use the remote address
		return remoteAddr
	}

	// Request is from a trusted proxy, check headers for real IP
	for _, header := range cfg.IPHeaders {
		if ip := extractIPFromHeader(r, header); ip != "" {
			return ip
		}
	}

	// Fallback to remote address if no IP found in headers
	return remoteAddr
}

// extractIPFromHeader extracts IP from a specific header.
func extractIPFromHeader(r *http.Request, headerName string) string {
	headerValue := r.Header.Get(headerName)
	if headerValue == "" {
		return ""
	}

	switch headerName {
	case ForwardedForHeader:
		return extractFromXForwardedFor(headerValue)
	case ForwardedHeader:
		return extractFromForwarded(headerValue)
	default:
		return extractFirstValidIP(headerValue)
	}
}

// extractFromXForwardedFor extracts IP from X-Forwarded-For header.
func extractFromXForwardedFor(value string) string {
	// X-Forwarded-For: client, proxy1, proxy2
	ips := strings.Split(value, ",")
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}

// extractFromForwarded extracts IP from Forwarded header (RFC 7239).
func extractFromForwarded(value string) string {
	// Forwarded: for=192.0.2.60;proto=http;by=203.0.113.43
	parts := strings.Split(value, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "for=") {
			ip := strings.TrimPrefix(part, "for=")
			// Remove quotes if present
			ip = strings.Trim(ip, "\"")
			// Handle IPv6 with brackets
			if strings.HasPrefix(ip, "[") && strings.HasSuffix(ip, "]") {
				ip = ip[1 : len(ip)-1]
			}
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}
	return ""
}

// extractFirstValidIP extracts the first valid IP from a comma-separated list.
func extractFirstValidIP(value string) string {
	ips := strings.Split(value, ",")
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}

// parseTrustedNetworks parses trusted proxy IP addresses or CIDR ranges.
func parseTrustedNetworks(trustedProxies []string) []*net.IPNet {
	var nets []*net.IPNet
	for _, proxy := range trustedProxies {
		if network := parseProxyAddress(proxy); network != nil {
			nets = append(nets, network)
		}
	}
	return nets
}

// parseProxyAddress parses a single proxy address (CIDR or IP) into a network.
func parseProxyAddress(proxy string) *net.IPNet {
	if strings.Contains(proxy, "/") {
		return parseCIDRAddress(proxy)
	}
	return parseIPAddress(proxy)
}

// parseCIDRAddress parses a CIDR notation address.
func parseCIDRAddress(proxy string) *net.IPNet {
	_, network, err := net.ParseCIDR(proxy)
	if err != nil {
		return nil
	}
	return network
}

// parseIPAddress parses a single IP address and converts it to CIDR notation.
func parseIPAddress(proxy string) *net.IPNet {
	ip := net.ParseIP(proxy)
	if ip == nil {
		return nil
	}

	maskSize := getIPMaskSize(ip)
	_, network, err := net.ParseCIDR(proxy + "/" + strconv.Itoa(maskSize))
	if err != nil {
		return nil
	}
	return network
}

// getIPMaskSize returns the appropriate mask size for an IP address.
func getIPMaskSize(ip net.IP) int {
	if ip.To4() != nil {
		return _ipv4MaskSize
	}
	return _ipv6MaskSize
}

// isTrustedProxy checks if an IP is in the list of trusted proxies.
func isTrustedProxy(ip net.IP, trustedNets []*net.IPNet) bool {
	for _, network := range trustedNets {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// GetRealIP extracts the real IP from context.
func GetRealIP(ctx context.Context) string {
	if ip, ok := ctx.Value(_realIPKey).(string); ok {
		return ip
	}
	return ""
}

// WithRealIP adds a real IP to the context.
func WithRealIP(ctx context.Context, realIP string) context.Context {
	return context.WithValue(ctx, _realIPKey, realIP)
}
