//go:build !server

package oauth

import "github.com/smart-mcp-proxy/mcpproxy-go/internal/config"

func redactConfigWithTypedFields(cfg *config.Config) *config.Config {
	masked := *cfg
	if !LiveRedaction.RedactNested("", &masked) {
		return nil
	}
	return &masked
}
