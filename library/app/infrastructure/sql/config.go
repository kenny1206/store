package sql

type Config struct {
	Host          string
	Port          int16
	Username      string
	Password      string
	Database      string
	Verbose       bool
	Validate      bool
	SingularTable bool   `mapstructure:"singular_table"`
	EnableTX      bool   `mapstructure:"enable_tx"`
	TXConfigFile  string `mapstructure:"tx_config_file"`
}
