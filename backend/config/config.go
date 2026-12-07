package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port      string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	JWTSecret string
	B1Enabled bool
	B1URL     string
	B1Company string
	B1User    string
	B1Pass    string
	B1Whs     string
	B1Cash    string
	B1Card    string
	B1Transfer string
	B1Tax     string
	B1Insecure bool
	B1Lang    int
}

func Load() Config {
	return Config{
		Port:       getEnv("PORT", "8090"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPass:     getEnv("DB_PASS", "root"),
		DBName:     getEnv("DB_NAME", "pos_sap"),
		JWTSecret:  getEnv("JWT_SECRET", "pos-sap-secret-key-change-me"),
		B1Enabled:  getEnv("B1_ENABLED", "false") == "true",
		B1URL:      getEnv("B1_URL", ""),
		B1Company:  getEnv("B1_COMPANY_DB", ""),
		B1User:     getEnv("B1_USER", ""),
		B1Pass:     getEnv("B1_PASSWORD", ""),
		B1Whs:      getEnv("B1_WAREHOUSE", "01"),
		B1Cash:     getEnv("B1_CASH_ACCOUNT", ""),
		B1Card:     getEnv("B1_CARD_ACCOUNT", ""),
		B1Transfer: getEnv("B1_TRANSFER_ACCOUNT", ""),
		B1Tax:      getEnv("B1_TAX_CODE", "IVA"),
		B1Insecure: getEnv("B1_INSECURE_TLS", "true") == "true",
		B1Lang:     getEnvInt("B1_LANGUAGE", 25),
	}
}

func (c Config) DSN() string {
	return c.DBUser + ":" + c.DBPass + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?parseTime=true&charset=utf8mb4&loc=Local"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
