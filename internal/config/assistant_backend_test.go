package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAssistantBackendConfig(t *testing.T) {
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_URL", "")
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE", "")
	cfg, err := Load()
	if err != nil || cfg.AssistantBackendURL != "" || cfg.AssistantBackendToken != "" {
		t.Fatalf("default backend config = %+v, %v", cfg, err)
	}
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("test-connector-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_URL", "http://opentodo-echo:8080/turn")
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_TOKEN_FILE", file)
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AssistantBackendURL != "http://opentodo-echo:8080/turn" || cfg.AssistantBackendToken != "test-connector-token" {
		t.Fatalf("backend config = %+v", cfg)
	}
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_URL", "http://user:password@example.com/turn")
	if _, err := Load(); err == nil {
		t.Fatal("URL credentials accepted")
	}
	t.Setenv("OPENTODO_ASSISTANT_BACKEND_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("token file without URL accepted")
	}
}
