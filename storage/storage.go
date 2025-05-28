package storage

import (
	"context"

	"yapp/ent"
)

type Storage struct {
	DB *ent.Client
}

func New(driver, dataSource string) (*Storage, error) {
	client, err := ent.Open(driver, dataSource)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Storage{
		DB: client,
	}, nil
}

func (s *Storage) Close() error {
	if err := s.DB.Close(); err != nil {
		return err
	}

	return nil
}
