package platform

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	envAppPort       = "AAS_APP_PORT"
	envDatabaseDSN   = "AAS_DATABASE_DSN"
	envSessionSecret = "AAS_SESSION_SECRET"
	envStorageRoot   = "AAS_STORAGE_ROOT"
	envAppTimezone   = "AAS_APP_TIMEZONE"
	envVKEnabled     = "AAS_VK_ENABLED"
	envVKAPIToken    = "AAS_VK_API_TOKEN"
	envVKPeerID      = "AAS_VK_PEER_ID"
)

// Config carries the environment-driven runtime configuration baseline.
type Config struct {
	AppPort       string
	DatabaseDSN   string
	SessionSecret string
	StorageRoot   string
	AppTimezone   string
	VKEnabled     bool
	VKAPIToken    string
	VKPeerID      string
}

// LoadConfigFromEnv loads the minimum MVP runtime configuration from the environment.
func LoadConfigFromEnv() (Config, error) {
	vkEnabled, err := readBoolEnv(envVKEnabled, false)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppPort:       readRequiredEnv(envAppPort),
		DatabaseDSN:   readRequiredEnv(envDatabaseDSN),
		SessionSecret: readRequiredEnv(envSessionSecret),
		StorageRoot:   readRequiredEnv(envStorageRoot),
		AppTimezone:   readRequiredEnv(envAppTimezone),
		VKEnabled:     vkEnabled,
		VKAPIToken:    os.Getenv(envVKAPIToken),
		VKPeerID:      os.Getenv(envVKPeerID),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate enforces the minimum approved environment contract for the MVP.
func (c Config) Validate() error {
	switch {
	case c.AppPort == "":
		return fmt.Errorf("%s is required", envAppPort)
	case c.DatabaseDSN == "":
		return fmt.Errorf("%s is required", envDatabaseDSN)
	case c.SessionSecret == "":
		return fmt.Errorf("%s is required", envSessionSecret)
	case c.StorageRoot == "":
		return fmt.Errorf("%s is required", envStorageRoot)
	case c.AppTimezone == "":
		return fmt.Errorf("%s is required", envAppTimezone)
	case c.VKEnabled && c.VKAPIToken == "":
		return fmt.Errorf("%s is required when %s=true", envVKAPIToken, envVKEnabled)
	case c.VKEnabled && c.VKPeerID == "":
		return fmt.Errorf("%s is required when %s=true", envVKPeerID, envVKEnabled)
	default:
		return nil
	}
}

func readRequiredEnv(key string) string {
	return os.Getenv(key)
}

func readBoolEnv(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, errors.New("invalid boolean value for " + key)
	}

	return parsed, nil
}
