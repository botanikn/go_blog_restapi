package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env        string         `yaml:"env" env-default:"local"`
	HTTPServer HTTPServerConf `yaml:"http_server" env-required:"true"`
	Database   DatabaseConf   `yaml:"database" env-required:"true"`
	SSO        SSO            `yaml:"sso" env-required:"true"`
}

type HTTPServerConf struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	Timeout string `yaml:"timeout"`
	AppID   int64  `yaml:"app_id"`
}

type DatabaseConf struct {
	Driver   string `yaml:"driver"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type SSO struct {
	Addr    string        `yaml:"address"`
	Timeout time.Duration `yaml:"timeout"`
	Retries int           `yaml:"retries_count"`
}

func NewConfig() *Config {
	cfg := &Config{}
	if err := cleanenv.ReadConfig("config/config.yaml", cfg); err != nil {
		panic(fmt.Sprintf("failed to read config file: %v", err.Error()))
	}

	return cfg
}
