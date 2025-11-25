package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser             string
	DBPassword         string
	DBHost             string
	DBPort             string
	DBName             string
	DBSSLMode          string
	DBQueryLimit       int
	DBKeepRecentEvents bool

	RelayName        string
	RelayDescription string
	RelayPubKey      string

	AuthorizedPubKeys []string

	Host string
	Port string
}

func Load() *Config {
	godotenv.Load()

	cfg := &Config{
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "qubestr"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		RelayName:        "Qubestr: A Specialized Nostr Relay for HyperQube Network",
		RelayDescription: "Supports HyperQube's custom events (kinds 33321 and 3333) for managing HyperQube nodes.",
		RelayPubKey:      getEnv("RELAY_ADMIN_PUBKEY", ""),

		Host: getEnv("HOST", "0.0.0.0"),
		Port: getEnv("PORT", "3334"),
	}

	if authorizedPubKeysStr := getEnv("AUTHORIZED_PUBKEYS", ""); authorizedPubKeysStr != "" {
		cfg.AuthorizedPubKeys = strings.Split(authorizedPubKeysStr, ",")
	}

	queryLimitStr := getEnv("DB_QUERY_LIMIT", "100")
	queryLimit, err := strconv.Atoi(queryLimitStr)
	if err != nil {
		log.Printf("Warning: Invalid DB_QUERY_LIMIT value '%s', using default 100. Error: %v", queryLimitStr, err)
		queryLimit = 100
	}
	cfg.DBQueryLimit = queryLimit

	keepRecentEventsStr := getEnv("DB_KEEP_RECENT_EVENTS", "true")
	keepRecentEvents, err := strconv.ParseBool(keepRecentEventsStr)
	if err != nil {
		log.Printf("Warning: Invalid DB_KEEP_RECENT_EVENTS value '%s', using default true. Error: %v", keepRecentEventsStr, err)
		keepRecentEvents = true
	}
	cfg.DBKeepRecentEvents = keepRecentEvents

	return cfg
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
