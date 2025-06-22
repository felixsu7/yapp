package service

import (
	"context"

	"yapp"
)

type Board struct {
	ID          string
	Name        string
	Description string
	Category    string
}

type CreateBoardParams struct {
	Id          string
	Name        string
	Description string
	Category    string
}

type BoardQuery struct {
	BoardId  string
	Category string

	Limit  int
	Offset int

	SearchName        string
	SearchDescription string

	Count bool
}

type BoardQueryResult struct {
	Boards []*Board
	Count  int
}

func (r BoardQueryResult) One() *Board {
	if len(r.Boards) == 0 {
		return nil
	}

	return r.Boards[0]
}

type BoardDataLayer interface {
	Create(ctx context.Context, details *CreateBoardParams) (*Board, error)
	Query(ctx context.Context, query *BoardQuery) (*BoardQueryResult, error)
	Update(ctx context.Context, oldBoard *Board, newBoard *Board) (*Board, error)
}

type BoardService struct {
	dl     BoardDataLayer
	config *yapp.Config
}

func NewBoardService(dl BoardDataLayer, config *yapp.Config) *BoardService {
	return &BoardService{
		dl:     dl,
		config: config,
	}
}

func (bs *BoardService) Create(ctx context.Context, board *Board) (*Board, error) {
	if board.ID == "" {
		return nil, ErrBoardIdNotFilled
	}
	newBoard, err := bs.dl.Create(ctx, &CreateBoardParams{
		Id:          board.ID,
		Name:        board.Name,
		Description: board.Description,
		Category:    board.Category,
	})

	return newBoard, err
}

func (bs *BoardService) GetById(ctx context.Context, id string) (*Board, error) {
	board, err := bs.dl.Query(ctx, &BoardQuery{BoardId: id})
	if err != nil {
		return nil, err
	}
	return board.One(), err
}

func (bs *BoardService) Close() error {
	return ErrNotImplemented
}
