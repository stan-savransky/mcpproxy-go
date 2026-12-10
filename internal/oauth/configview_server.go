//go:build server

package oauth

import "github.com/smart-mcp-proxy/mcpproxy-go/internal/config"

func redactConfigWithTypedFields(cfg *config.Config) *config.Config {
	masked := *cfg
	if cfg.ServerEdition != nil {
		projection := *cfg.ServerEdition
		// Omit the typed duration from the JSON walk: its name would turn
		// the duration string into a mask that cannot be parsed on decode.
		projection.BearerTokenTTL = 0
		masked.ServerEdition = &projection
	}
	if !LiveRedaction.RedactNested("", &masked) {
		return nil
	}
	if masked.ServerEdition != nil {
		masked.ServerEdition.BearerTokenTTL = cfg.ServerEdition.BearerTokenTTL
	}
	return &masked
}
