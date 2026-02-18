package config

import "os"

type Config struct {
	DatabaseURL                string
	Port                       string
	CurrencyConverterURL       string
	AuthorizationServiceURL    string
	ServiceTimeout             string
}

func Load() *Config {
	return &Config{
		DatabaseURL:              getEnv("DATABASE_URL", "root:password@tcp(localhost:3306)/tx_manager_db?charset=utf8mb4&parseTime=True&loc=Local"),
		Port:                     getEnv("PORT", "8080"),
		CurrencyConverterURL:     getEnv("CURRENCY_CONVERTER_URL", "http://currency-converter.payments.svc.cluster.local"),
		AuthorizationServiceURL:  getEnv("AUTHORIZATION_SERVICE_URL", "http://authorization-service.payments.svc.cluster.local"),
		ServiceTimeout:           getEnv("SERVICE_TIMEOUT", "30"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
