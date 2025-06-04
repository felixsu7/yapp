package storage

import (
	"context"

	"yapp/ent"
)

// Storage holds persistent structs across requests as well as some wrapper functions around database operations that are not associated with any request.
type Storage struct {
	ORM    *ent.Client
	Config *Config
}

func New(cfg *Config) (*Storage, error) {
	client, err := ent.Open(cfg.Database.Driver, cfg.Database.Source)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Storage{
		ORM:    client,
		Config: cfg,
	}, nil
}

func (s *Storage) Close() error {
	if err := s.ORM.Close(); err != nil {
		return err
	}

	return nil
}
