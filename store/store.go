package store

import (
	"context"
	"yapp/ent"
)

// Store holds persistent structs across requests as well as some wrapper functions around database operations that are not associated with any request.
type Store struct {
	ORM    *ent.Client
	Config *Config
}

func New(cfg *Config) (*Store, error) {
	client, err := ent.Open(cfg.Database.Driver, cfg.Database.Source)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Store{
		ORM:    client,
		Config: cfg,
	}, nil
}

func (s *Store) Close() error {
	if err := s.ORM.Close(); err != nil {
		return err
	}

	return nil
}
