package config

import "os"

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
}

// New reads environment variables,
// and assigns them to `Config`.
func New() (*Config, error) {
	const prefix = "CHAMOIS_"

	return &Config{
		DataDir:  stringEnvDefault(prefix+"DATA_DIR", "data/"),
		DBName:   stringEnvDefault(prefix+"DB_PATH", "sqlite.db"),
		LogLevel: stringEnvDefault(prefix+"LOG_LEVEL", "INFO"),
		Port:     stringEnvDefault(prefix+"PORT", "8080"),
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
