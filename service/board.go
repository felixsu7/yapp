package service

import (
	"database/sql"

	"yapp"
	"yapp/service/datalayer/queries"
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
	config  *yapp.Config
	cache   map[string]*Board
}

func NewBoardService(db *sql.DB, config *yapp.Config) *BoardService {
	return &BoardService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[string]*Board),
	}
}

func (bs *BoardService) Close() error {
	return ErrNotImplemented
}
