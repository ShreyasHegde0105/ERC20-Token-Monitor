package main

import (
	"os"
	"strconv"
)

type Config struct {
	Database DatabaseConfig
	Ethereum EthereumConfig
}

type DatabaseConfig struct {
	Host     string
	User     string
	Password string
	DBName   string
	Port     int
}

type EthereumConfig struct {
	InfuraURL    string
	TokenAddress string
	StartBlock   uint64
	EndBlock     uint64
}

func LoadConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "0105"),
			DBName:   getEnv("DB_NAME", "erc20_monitor"),
			Port:     getEnvAsInt("DB_PORT", 5432),
		},
		Ethereum: EthereumConfig{
			InfuraURL:    getEnv("INFURA_URL", ""),
			TokenAddress: getEnv("TOKEN_ADDRESS", "0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT token
			StartBlock:   getEnvAsUint64("START_BLOCK", 23001764),
			EndBlock:     getEnvAsUint64("END_BLOCK", 23001766),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsUint64(key string, defaultValue uint64) uint64 {
	if value := os.Getenv(key); value != "" {
		if uintValue, err := strconv.ParseUint(value, 10, 64); err == nil {
			return uintValue
		}
	}
	return defaultValue
}


