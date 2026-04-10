package config

import (
	_ "flag"
	"fmt"
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	KeystoneURL  string
	NovaURL      string
	AuthUser     string
	AuthPassword string
	AuthProject  string
	AuthDomain   string
	ImageID      string
	FlavorID     string
	NetworkID    string
	VMName       string
	TimeoutSec   int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := defaultConfig()

	loadFromEnv(cfg)
	loadFromFlags(cfg)

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		KeystoneURL: "http://localhost:5000/v3",
		NovaURL:     "http://localhost:8774/v2.1",
		AuthDomain:  "default",
		VMName:      "go-api-vm",
		TimeoutSec:  30,
	}
}

func loadFromEnv(cfg *Config) {
	setIfEnv(&cfg.AuthUser, "OS_USERNAME")
	setIfEnv(&cfg.AuthPassword, "OS_PASSWORD")
	setIfEnv(&cfg.AuthProject, "OS_PROJECT_NAME")
	setIfEnv(&cfg.ImageID, "OS_IMAGE_ID")
	setIfEnv(&cfg.FlavorID, "OS_FLAVOR_ID")
	setIfEnv(&cfg.NetworkID, "OS_NETWORK_ID")
}

func setIfEnv(field *string, key string) {
	if val := os.Getenv(key); val != "" {
		*field = val
	}
}

func validate(cfg *Config) error {
	if cfg.AuthPassword == "" {
		return fmt.Errorf("password is required (flag or OS_PASSWORD)")
	}
	if cfg.ImageID == "" || cfg.FlavorID == "" || cfg.NetworkID == "" {
		return fmt.Errorf("image, flavor and network IDs are required")
	}
	return nil
}
