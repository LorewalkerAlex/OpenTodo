package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

func (c *Config) loadAssistantBackend() error {
	raw := strings.TrimSpace(os.Getenv("OPENTODO_ASSISTANT_BACKEND_URL"))
	tokenFile := strings.TrimSpace(os.Getenv("OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE"))
	if raw == "" && tokenFile == "" {
		return nil
	}
	if raw == "" || tokenFile == "" {
		return fmt.Errorf("OPENTODO_ASSISTANT_BACKEND_URL and OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE go together")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("OPENTODO_ASSISTANT_BACKEND_URL must be an http(s) endpoint without credentials, query or fragment")
	}
	token, err := os.ReadFile(tokenFile)
	if err != nil {
		return fmt.Errorf("OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE: %w", err)
	}
	value := strings.TrimSpace(string(token))
	if len(value) < 16 || len(value) > 4096 {
		return fmt.Errorf("OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE must contain 16 to 4096 characters")
	}
	c.AssistantBackendURL = raw
	c.AssistantBackendToken = value
	return nil
}
