package service

import (
	"database/sql"
	"yapp/queries"
)

type Board struct {
	ID          string
	Name        string
	Description string
	Category    string
}

type BoardService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config
	cache   map[string]*Board
}

func NewBoardService(db *sql.DB, config *Config) (*BoardService, error) {
	return &BoardService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[string]*Board),
	}, nil
}

func (bs *BoardService) Close() error {
	return ErrNotImplemented
}
