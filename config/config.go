package config

import (
	"errors"
	"os"
	"time"

	"github.com/kkyr/fig"
)

var ErrPasswordInvaildLength = errors.New("password lengths should be between 1 to 72")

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
	Sessions struct {
		ExpirationDuration time.Duration `default:"168h"` // 7 days.
	}
	Usernames struct {
		MinLength int `default:"4"`
		MaxLength int `default:"24"`
	}
	Emails struct {
		// Fig moment...
		RequiredOnRegistration       string `default:"true"`
		AllowMultipleUsersOnOneEmail string `default:"false"`
	}
	Passwords struct {
		MinLength int `default:"8"`
		MaxLength int `default:"72"`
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

	if err != nil {
		return nil, err
	}

	if cfg.Passwords.MinLength < 1 || cfg.Passwords.MaxLength > 72 {
		return nil, ErrPasswordInvaildLength
	}

	return cfg, nil
}
