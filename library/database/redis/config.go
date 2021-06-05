package redis

type SentinelConfig struct {
	SentinelAddrs    []string `mapstructure:"sentinel_addrs"`
	MasterName       string   `mapstructure:"master_name"`
	SentinelPassword string   `mapstructure:"sentinel_password"`
}

type Config struct {
	SentinelConfig `mapstructure:",squash"`
	Address        string
	Password       string
	Database       int
}
