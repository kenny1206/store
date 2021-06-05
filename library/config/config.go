package config

import (
	"github.com/spf13/viper"
	"store/library/database/sql"
)

// Config top-level configuration
type Config struct {
	Env      string             `mapstructure:"env"`
	LogLevel string             `mapstructure:"log_level"`
	App      App                `mapstructure:"app"`
	Yaeger   Yaeger             `mapstructure:"yaeger"`
	Servers  map[string]*Server `mapstructure:"servers"`
	DB       sql.Config
}

type App struct {
	Name             string
	GRPCAddress      string `mapstructure:"grpc_address"`
	HTTPAddress      string `mapstructure:"http_address"`
	DEBUGAddress     string `mapstructure:"debug_address"`
	WebSocketAddress string `mapstructure:"websocket_address"`
}

type Server struct {
	Address string
	Cert    string
}

type Yaeger struct {
	SamplingServerURL  string `mapstructure:"sampling_server_url"`
	LocalAgentHostPort string `mapstructure:"local_agent_host_port"`
}

// Parse 读取配置
func Parse(file string, cfg interface{}) error {
	var err error

	viper.SetConfigFile(file)
	if err = viper.ReadInConfig(); err != nil {
		return err
	}

	err = viper.Unmarshal(cfg)
	return err
}
