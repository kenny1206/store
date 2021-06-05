package config

import (
	"store/library/config"
	"store/library/database/sql"
)

// Config top-level configuration
type Config struct {
	config.Config `mapstructure:",squash"`
	DB            sql.Config
}
