package config

import (
	"os"

	"github.com/kkyr/fig"
)

type Config struct {
	Server struct {
		Address string `default:":8080"`
	}
	Database struct {
		Driver string `validate:"required"`
		Source string `validate:"required"`
	}
	Logger struct {
		Level string `default:"info"`
		File  string
	}
}

func Load() (*Config, error) {
	cfg := new(Config)

	var err error

	name, exists := os.LookupEnv("YAPP_CONFIG")

	if exists {
		err = fig.Load(cfg, fig.UseEnv("yapp"), fig.File(name))
	} else {
		err = fig.Load(cfg, fig.UseEnv("yapp"))
	}

	return cfg, err
}
