package asset

import "embed"

//go:embed sql/migration
var MigrationFS embed.FS

const (
	MigrationPath = "sql/migration"
	InitSQL       = "0001_init.sql"
)
