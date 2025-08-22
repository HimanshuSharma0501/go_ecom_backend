package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServicePort string
}

func GetConfig(envPath string) (*Config, error) {
	// Load environment variables from the .env file
	if err := godotenv.Load(envPath); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	config := &Config{
		ServicePort: os.Getenv("SERVICE_PORT"),
	}

	if config.ServicePort == "" {
		return nil, fmt.Errorf("SERVICE_PORT is not set in the environment")
	}

	return config, nil
}
