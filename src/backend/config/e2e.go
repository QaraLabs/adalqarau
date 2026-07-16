package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

type E2EPasswordAuthSettings struct {
	Enabled              bool
	PrincipalID          int32
	Origin               string
	TrustedProxies       []netip.Prefix
	InsecureLoopbackHTTP bool
}

func (c Config) E2ESettings() (E2EPasswordAuthSettings, error) {
	enabled := false
	if raw := strings.TrimSpace(c.E2e.PasswordAuthEnabled); raw != "" {
		var err error
		enabled, err = strconv.ParseBool(raw)
		if err != nil {
			return E2EPasswordAuthSettings{}, fmt.Errorf("E2E_PASSWORD_AUTH_ENABLED must be true or false")
		}
	}

	principalID64 := int64(0)
	if raw := strings.TrimSpace(c.E2e.PrincipalUserId); raw != "" {
		var err error
		principalID64, err = strconv.ParseInt(raw, 10, 32)
		if err != nil || principalID64 < 0 {
			return E2EPasswordAuthSettings{}, fmt.Errorf("E2E_PRINCIPAL_USER_ID must be a non-negative integer")
		}
	}

	origin, err := parseE2EOrigin(c.E2e.PasswordAuthOrigin)
	if err != nil {
		return E2EPasswordAuthSettings{}, err
	}
	trustedProxies, err := parseTrustedProxyPrefixes(c.E2e.TrustedProxyCidrs)
	if err != nil {
		return E2EPasswordAuthSettings{}, err
	}
	insecureLoopbackHTTP := false
	if raw := strings.TrimSpace(c.E2e.InsecureLoopbackHttp); raw != "" {
		insecureLoopbackHTTP, err = strconv.ParseBool(raw)
		if err != nil {
			return E2EPasswordAuthSettings{}, fmt.Errorf(
				"E2E_INSECURE_LOOPBACK_HTTP must be true or false",
			)
		}
	}

	settings := E2EPasswordAuthSettings{
		Enabled:              enabled,
		PrincipalID:          int32(principalID64),
		Origin:               origin,
		TrustedProxies:       trustedProxies,
		InsecureLoopbackHTTP: insecureLoopbackHTTP,
	}
	if settings.Enabled && settings.PrincipalID <= 0 {
		return E2EPasswordAuthSettings{}, fmt.Errorf(
			"E2E_PRINCIPAL_USER_ID must be positive when password auth is enabled",
		)
	}
	if settings.Enabled && settings.Origin == "" {
		return E2EPasswordAuthSettings{}, fmt.Errorf(
			"E2E_PASSWORD_AUTH_ORIGIN is required when password auth is enabled",
		)
	}
	if settings.Origin != "" {
		parsedOrigin, parseErr := url.Parse(settings.Origin)
		if parseErr != nil {
			return E2EPasswordAuthSettings{}, fmt.Errorf("parse E2E password auth origin: %w", parseErr)
		}
		if settings.InsecureLoopbackHTTP {
			if parsedOrigin.Scheme != "http" || !isLoopbackHostname(parsedOrigin.Hostname()) {
				return E2EPasswordAuthSettings{}, fmt.Errorf(
					"E2E_INSECURE_LOOPBACK_HTTP requires an HTTP loopback origin",
				)
			}
		} else if parsedOrigin.Scheme != "https" {
			return E2EPasswordAuthSettings{}, fmt.Errorf(
				"E2E_PASSWORD_AUTH_ORIGIN must use HTTPS unless loopback HTTP is explicitly enabled",
			)
		}
	}

	return settings, nil
}

func isLoopbackHostname(hostname string) bool {
	if strings.EqualFold(strings.TrimSpace(hostname), "localhost") {
		return true
	}
	address, err := netip.ParseAddr(hostname)
	return err == nil && address.IsLoopback()
}

func parseE2EOrigin(value string) (string, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", nil
	}

	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" ||
		(parsed.Path != "" && parsed.Path != "/") {
		return "", fmt.Errorf("E2E_PASSWORD_AUTH_ORIGIN must be an HTTP(S) origin without a path")
	}

	return parsed.Scheme + "://" + parsed.Host, nil
}

func parseTrustedProxyPrefixes(value string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for entry := range strings.SplitSeq(value, ",") {
		candidate := strings.TrimSpace(entry)
		if candidate == "" {
			continue
		}

		prefix, err := netip.ParsePrefix(candidate)
		if err != nil {
			address, addressErr := netip.ParseAddr(candidate)
			if addressErr != nil {
				return nil, fmt.Errorf("E2E_TRUSTED_PROXY_CIDRS contains an invalid address or CIDR")
			}
			prefix = netip.PrefixFrom(address, address.BitLen())
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}
