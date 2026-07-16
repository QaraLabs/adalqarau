package config

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestE2ESettingsDefaultsToDisabled(t *testing.T) {
	t.Parallel()

	settings, err := (Config{}).E2ESettings()

	require.NoError(t, err)
	require.False(t, settings.Enabled)
	require.Zero(t, settings.PrincipalID)
}

func TestE2ESettingsEnabled(t *testing.T) {
	t.Parallel()

	cfg := Config{E2e: ConfigE2e{
		PasswordAuthEnabled: "true",
		PasswordAuthOrigin:  "https://e2e.adalqarau.test",
		PrincipalUserId:     "42",
		TrustedProxyCidrs:   "10.0.0.0/8, 2001:db8::1",
	}}

	settings, err := cfg.E2ESettings()

	require.NoError(t, err)
	require.True(t, settings.Enabled)
	require.Equal(t, int32(42), settings.PrincipalID)
	require.Equal(t, "https://e2e.adalqarau.test", settings.Origin)
	require.False(t, settings.InsecureLoopbackHTTP)
	require.Equal(t, []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("2001:db8::1/128"),
	}, settings.TrustedProxies)
}

func TestE2ESettingsRejectsUnsafeConfiguration(t *testing.T) {
	t.Parallel()

	tests := map[string]ConfigE2e{
		"invalid enabled value": {
			PasswordAuthEnabled: "sometimes",
		},
		"missing principal": {
			PasswordAuthEnabled: "true",
			PasswordAuthOrigin:  "https://e2e.adalqarau.test",
			PrincipalUserId:     "0",
		},
		"origin with credentials": {
			PasswordAuthEnabled: "true",
			PasswordAuthOrigin:  "https://user@example.test",
			PrincipalUserId:     "42",
		},
		"origin with path": {
			PasswordAuthEnabled: "true",
			PasswordAuthOrigin:  "https://example.test/path",
			PrincipalUserId:     "42",
		},
		"invalid trusted proxy": {
			PasswordAuthEnabled: "true",
			PasswordAuthOrigin:  "https://example.test",
			PrincipalUserId:     "42",
			TrustedProxyCidrs:   "not-an-address",
		},
		"http without loopback opt in": {
			PasswordAuthEnabled: "true",
			PasswordAuthOrigin:  "http://localhost:3000",
			PrincipalUserId:     "42",
		},
		"insecure non-loopback origin": {
			PasswordAuthEnabled:  "true",
			PasswordAuthOrigin:   "http://example.test",
			PrincipalUserId:      "42",
			InsecureLoopbackHttp: "true",
		},
	}

	for name, e2e := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := (Config{E2e: e2e}).E2ESettings()
			require.Error(t, err)
		})
	}
}

func TestE2ESettingsAllowsExplicitLoopbackHTTP(t *testing.T) {
	t.Parallel()

	settings, err := (Config{E2e: ConfigE2e{
		PasswordAuthEnabled:  "true",
		PasswordAuthOrigin:   "http://127.0.0.1:3000",
		PrincipalUserId:      "42",
		InsecureLoopbackHttp: "true",
	}}).E2ESettings()

	require.NoError(t, err)
	require.True(t, settings.InsecureLoopbackHTTP)
}
