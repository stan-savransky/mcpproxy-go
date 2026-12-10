//go:build server

package oauth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/smart-mcp-proxy/mcpproxy-go/internal/config"
)

func TestRedactedConfig_ServerEditionKeepsBearerTokenTTL(t *testing.T) {
	const secret = "fixture-client-secret"
	const ttl = config.Duration(time.Hour)
	cfg := config.DefaultConfig()
	cfg.ServerEdition = &config.ServerEditionConfig{
		Enabled:        true,
		BearerTokenTTL: ttl,
		OAuth:          &config.ServerEditionOAuthConfig{ClientSecret: secret},
	}

	got := RedactedConfig(cfg)
	require.NotNil(t, got)
	require.NotNil(t, got.ServerEdition)
	require.Equal(t, ttl, got.ServerEdition.BearerTokenTTL)
	require.NotNil(t, got.ServerEdition.OAuth)
	require.Equal(t, MaskValue(secret), got.ServerEdition.OAuth.ClientSecret)
	require.Equal(t, secret, cfg.ServerEdition.OAuth.ClientSecret)
	require.Equal(t, ttl, cfg.ServerEdition.BearerTokenTTL)
}
