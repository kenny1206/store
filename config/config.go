package config

import (
	"store/library/app/infrastructure/sql"
	"store/library/config"
)

// Config top-level configuration
type Config struct {
	config.Config  `mapstructure:",squash"`
	DB             sql.Config
	ProductService config.Server
}
