package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config stores configuration of chamois.
type Config struct {
	// DataDir stores the data directory.
	DataDir string
	// DBName is the database filename.
	DBName string
	// LogLevel defines the slog level (DEBUG, INFO, WARN, ERROR).
	LogLevel string
	// Port specifies the listen port of HTTP server.
	Port string
	// SessionLifetime defines the session lifetime in minutes.
	SessionLifetime int
}

// New reads environment variables,
// and assigns them to `Config`.
func New() (*Config, error) {
	const prefix = "CHAMOIS_"

	sessionLifetime, err := intEnvDefault(prefix+"SESSION_LIFETIME", 120)
	if err != nil {
		return nil, fmt.Errorf("invalid CHAMOIS_SESSION_LIFETIME: %w", err)
	}
	if sessionLifetime <= 0 {
		return nil, fmt.Errorf("CHAMOIS_SESSION_LIFETIME should be greater than 0")
	}

	return &Config{
		DataDir:         stringEnvDefault(prefix+"DATA_DIR", "data/"),
		DBName:          stringEnvDefault(prefix+"DB_NAME", "sqlite.db"),
		LogLevel:        stringEnvDefault(prefix+"LOG_LEVEL", "INFO"),
		Port:            stringEnvDefault(prefix+"PORT", "8080"),
		SessionLifetime: sessionLifetime,
	}, nil
}

// stringEnvDefault reads an environment variable with string type.
// If the environment variable does not set, it returns `defaultValue`.
func stringEnvDefault(key, defaultValue string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}
	return val
}

// intEnvDefault reads an environment variable, converts it to int type,
// and returns error if the convertion failed.
func intEnvDefault(key string, defaultValue int) (int, error) {
	strVal, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue, nil
	}

	return strconv.Atoi(strVal)
}
