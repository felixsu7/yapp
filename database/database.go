package database

import (
	"context"

	_ "github.com/mattn/go-sqlite3"
	"yapp/ent"
)

type Database struct {
	Client *ent.Client
}

func New(driver, dataSource string) (*Database, error) {
	client, err := ent.Open(driver, dataSource)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Database{
		Client: client,
	}, nil
}

func (db *Database) Close() error {
	if err := db.Client.Close(); err != nil {
		return err
	}

	return nil
}
