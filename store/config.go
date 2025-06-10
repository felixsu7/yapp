package store

import (
	"errors"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

var ErrPasswordInvaildLength = errors.New("password lengths should be between 1 to 72")

type Config struct {
	Server struct {
		Address           string        `env-default:":8080" env:"YAPP_ADDRESS"`
		ReadHeaderTimeout time.Duration `env-default:"5s"`
		GracefulShutdown  time.Duration `env-default:"25s"`
		PublicDir         string        `env-default:"public/"`
	}
	Database struct {
		Driver string `env-required:"true" env:"YAPP_DBDRIVER"`
		Source string `env-required:"true" env:"YAPP_DBSOURCE"`
	}
	Logger struct {
		Level string `env-default:"info"`
		File  string `env:"YAPP_LOGFILE"`
	}
	Sessions struct {
		ExpirationDuration time.Duration `env-default:"168h"` // 7 days.
	}
	Usernames struct {
		MinLength int `env-default:"4"`
		MaxLength int `env-default:"24"`
	}
	Emails struct {
		RequiredOnRegistration       bool `env-default:"true"`
		AllowMultipleUsersOnOneEmail bool `env-default:"false"`
	}
	Passwords struct {
		MinLength int `env-default:"8"`
		MaxLength int `env-default:"72"`
	}
}

func LoadConfig(name string) (*Config, error) {
	cfg := new(Config)

	var err error

	if name != "" {
		err = cleanenv.ReadConfig(name, cfg)
	} else {
		err = cleanenv.ReadConfig("config.toml", cfg)
	}

	if err != nil {
		return nil, err
	}

	if cfg.Passwords.MinLength < 1 || cfg.Passwords.MaxLength > 72 {
		return nil, ErrPasswordInvaildLength
	}

	return cfg, nil
}
