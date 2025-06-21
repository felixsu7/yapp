package service

import (
	"yapp"
)

type Services struct {
	User    *UserService
	Session *SessionService
	Post    *PostService
	Board   *BoardService
	Config  *yapp.Config
}

// func New(db *sql.DB, config *yapp.Config) (*Services, error) {
// 	user, err := NewUserService(db, config)
// 	if err != nil {
// 		return nil, fmt.Errorf("new user service: %w", err)
// 	}
// 	session, err := NewSessionService(db, config)
// 	if err != nil {
// 		return nil, fmt.Errorf("new session service: %w", err)
// 	}
// 	post, err := NewPostService(datalayer.NewInMemPostService(), config)
// 	if err != nil {
// 		return nil, fmt.Errorf("new post service: %w", err)
// 	}
// 	board, err := NewBoardService(db, config)
// 	if err != nil {
// 		return nil, fmt.Errorf("new board service: %w", err)
// 	}
//
// 	return &Services{
// 		User:    user,
// 		Session: session,
// 		Post:    post,
// 		Board:   board,
// 		Config:  config,
// 	}, nil
// }

func (s *Services) Init() error {
	return ErrNotImplemented
}

func (s *Services) Close() error {
	// return ErrNotImplemented
	return nil
}
