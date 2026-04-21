package platform

import "testing"

func TestConfigValidateRequiresVKTokenWhenEnabled(t *testing.T) {
	cfg := Config{
		AppPort:       "8080",
		DatabaseDSN:   "postgres://example",
		SessionSecret: "secret",
		StorageRoot:   "./storage",
		AppTimezone:   "Europe/Moscow",
		VKEnabled:     true,
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected VK token validation error when VK is enabled")
	}
}

func TestConfigValidateDoesNotRequireGlobalVKPeerID(t *testing.T) {
	cfg := Config{
		AppPort:       "8080",
		DatabaseDSN:   "postgres://example",
		SessionSecret: "secret",
		StorageRoot:   "./storage",
		AppTimezone:   "Europe/Moscow",
		VKEnabled:     true,
		VKAPIToken:    "token",
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected config to validate without a global VK peer id: %v", err)
	}
}
