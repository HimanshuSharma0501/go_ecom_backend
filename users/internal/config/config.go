package config

import (
	"fmt"

	"github.com/joho/godotenv"
)

type Config struct {
	ServicePort string
	DbConfig    DbConfig
}
type DbConfig struct {
	DbUrl  string
	DbUser string
	DbPw   string
	DbName string
}

func GetConfig(envPath string) (*Config, error) {
	// Load environment variables from the .env file
	envMap, err := godotenv.Read(envPath)
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	config := &Config{
		ServicePort: envMap["SERVICE_PORT"],
		DbConfig: DbConfig{
			DbUrl:  envMap["DB_URL"],
			DbUser: envMap["DB_USER"],
			DbPw:   envMap["DB_PASSWORD"],
			DbName: envMap["DB_NAME"],
		},
	}

	if config.ServicePort == "" {
		return nil, fmt.Errorf("SERVICE_PORT is not set in the environment")
	}

	return config, nil
}
