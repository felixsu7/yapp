package storage

import (
	"context"

	"yapp/config"
	"yapp/ent"
)

type Storage struct {
	ORM *ent.Client
	cfg *config.Config
}

func New(cfg *config.Config) (*Storage, error) {
	client, err := ent.Open(cfg.Database.Driver, cfg.Database.Source)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Storage{
		ORM: client,
		cfg: cfg,
	}, nil
}

func (s *Storage) Close() error {
	if err := s.ORM.Close(); err != nil {
		return err
	}

	return nil
}
