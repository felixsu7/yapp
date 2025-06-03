package storage

import (
	"context"
	"errors"
	"strings"

	"yapp/config"
	"yapp/ent"
)

var (
	ErrCannotParseBool       = errors.New("cannot parse bool")
	ErrInvalidConfigOneEmail = errors.New("invaild config: AllowMultipleUsersOnOneEmail")
	ErrInvalidConfigRequired = errors.New("invaild config: EmailRequiredOnRegistration")
)

type Storage struct {
	ORM                          *ent.Client
	cfg                          *config.Config
	EmailRequiredOnRegistration  bool
	AllowMultipleUsersOnOneEmail bool
}

func New(cfg *config.Config) (*Storage, error) {
	required, err := parseBool(cfg.Emails.RequiredOnRegistration)
	if err != nil {
		return nil, ErrInvalidConfigRequired
	}

	oneEmail, err := parseBool(cfg.Emails.AllowMultipleUsersOnOneEmail)
	if err != nil {
		return nil, ErrInvalidConfigOneEmail
	}

	client, err := ent.Open(cfg.Database.Driver, cfg.Database.Source)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Storage{
		ORM:                          client,
		cfg:                          cfg,
		EmailRequiredOnRegistration:  required,
		AllowMultipleUsersOnOneEmail: oneEmail,
	}, nil
}

func (s *Storage) Close() error {
	if err := s.ORM.Close(); err != nil {
		return err
	}

	return nil
}

func parseBool(data string) (bool, error) {
	loweredCase := strings.ToLower(data)

	switch loweredCase {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, ErrCannotParseBool
	}
}
