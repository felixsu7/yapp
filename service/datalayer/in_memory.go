package datalayer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"yapp/service"
)

type InMemUserDataLayer struct {
	users   map[int64]*service.User
	counter int64

	mu sync.RWMutex
}

type usersSave struct {
	Users   map[int64]*service.User
	Counter int64
}

func NewInMemUserDataLayer() *InMemUserDataLayer {
	return &InMemUserDataLayer{
		users: make(map[int64]*service.User),
	}
}

func NewInMemUserDataLayerFromJSON(r io.Reader) (*InMemUserDataLayer, error) {
	decoded := usersSave{}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading from r: %w", err)
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("unmarshaling json: %w", err)
	}

	return &InMemUserDataLayer{
		users:   decoded.Users,
		counter: decoded.Counter,
	}, nil
}

func (dl *InMemUserDataLayer) Save(w io.Writer) error {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	encoded, err := json.Marshal(usersSave{Users: dl.users, Counter: dl.counter})
	if err != nil {
		return fmt.Errorf("marshaling data layer to json: %w", err)
	}
	if _, err := w.Write(encoded); err != nil {
		return fmt.Errorf("while writing marshaled data layer: %w", err)
	}

	return nil
}

func (dl *InMemUserDataLayer) Create(ctx context.Context, details *service.CreateUserParams) (*service.User, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	dl.counter++

	user := &service.User{
		ID:             dl.counter,
		Username:       details.Username,
		EmailAddress:   details.EmailAddress,
		PasswordHash:   details.PasswordHash,
		DisplayName:    details.DisplayName,
		RegisteredAt:   time.Now(),
		CurrentSession: "",
	}

	dl.users[user.ID] = user

	return user, nil
}

func checkUser(user *service.User, query *service.UserQuery) bool {
	if query.UserId != 0 && user.ID != query.UserId {
		return false
	}

	if query.Username != "" && user.Username != query.Username {
		return false
	}

	if query.Email != "" && user.EmailAddress != query.Email {
		return false
	}

	if !query.RegisteredAfter.IsZero() && user.RegisteredAt.Before(query.RegisteredAfter) {
		return false
	}

	if !query.RegisteredBefore.IsZero() && user.RegisteredAt.After(query.RegisteredBefore) {
		return false
	}

	if query.SearchName != "" {
		inUsername := strings.Contains(user.Username, query.SearchName)
		inDisplayName := strings.Contains(user.DisplayName, query.SearchName)

		return inUsername || inDisplayName
	}

	return true
}

func (dl *InMemUserDataLayer) Query(ctx context.Context, query *service.UserQuery) (*service.UserQueryResult, error) {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	if query.UserId != 0 {
		user, exists := dl.users[query.UserId]
		if !exists {
			return nil, service.ErrUserNotExist
		}
		if !checkUser(user, query) {
			return &service.UserQueryResult{}, nil
		}
		return &service.UserQueryResult{
			Users: []*service.User{user},
			Count: 1,
		}, nil
	}

	users := make([]*service.User, 0, query.Limit)
	var offsetCounter int
	for _, user := range dl.users {
		if !checkUser(user, query) {
			continue
		}

		if offsetCounter >= query.Offset {
			users = append(users, user)
		}
		offsetCounter++

		if query.Limit != 0 && len(users) >= query.Limit {
			break
		}
	}

	result := service.UserQueryResult{
		Count: len(users),
	}

	if !query.Count {
		result.Users = users
	}

	return &result, nil
}

func (dl *InMemUserDataLayer) Update(ctx context.Context, oldUser *service.User, newUser *service.User) (*service.User, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	if oldUser.ID != newUser.ID {
		return nil, service.ErrCannotChangeDataId
	}

	existingUser, exists := dl.users[oldUser.ID]
	if !exists {
		return nil, service.ErrUserNotExist
	}

	if existingUser.ID != oldUser.ID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingUser.Username != oldUser.Username {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingUser.EmailAddress != oldUser.EmailAddress {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !bytes.Equal(existingUser.PasswordHash, oldUser.PasswordHash) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingUser.DisplayName != oldUser.DisplayName {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !existingUser.RegisteredAt.Equal(oldUser.RegisteredAt) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingUser.CurrentSession != oldUser.CurrentSession {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	dl.users[newUser.ID] = newUser

	return newUser, nil
}

type InMemSessionDataLayer struct {
	sessions map[string]*service.Session

	mu sync.RWMutex
}

type sessionsSave struct {
	Sessions map[string]*service.Session
}

func NewInMemSessionDataLayer() *InMemSessionDataLayer {
	return &InMemSessionDataLayer{
		sessions: make(map[string]*service.Session),
	}
}

func NewInMemSessionDataLayerFromJSON(r io.Reader) (*InMemSessionDataLayer, error) {
	decoded := sessionsSave{}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading from r: %w", err)
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("unmarshaling json: %w", err)
	}

	return &InMemSessionDataLayer{
		sessions: decoded.Sessions,
	}, nil
}

func (dl *InMemSessionDataLayer) Save(w io.Writer) error {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	encoded, err := json.Marshal(sessionsSave{Sessions: dl.sessions})
	if err != nil {
		return fmt.Errorf("marshaling data layer to json: %w", err)
	}
	if _, err := w.Write(encoded); err != nil {
		return fmt.Errorf("while writing marshaled data layer: %w", err)
	}

	return nil
}

func (dl *InMemSessionDataLayer) Create(ctx context.Context, details *service.CreateSessionParams) (*service.Session, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	if _, exists := dl.sessions[details.Token]; exists {
		return nil, service.ErrSessionExist
	}

	session := &service.Session{
		Token:   details.Token,
		OwnerID: details.OwnerId,
		Issued:  details.Issued,
		Expires: details.Expiry,
		Expired: false,
	}

	dl.sessions[session.Token] = session

	return session, nil
}

func checkSession(session *service.Session, query *service.SessionQuery) bool {
	if query.Token != "" && session.Token != query.Token {
		return false
	}

	if query.OwnerId != 0 && session.OwnerID != query.OwnerId {
		return false
	}

	if session.Expired != query.Expired {
		return false
	}

	return true
}

func (dl *InMemSessionDataLayer) Query(ctx context.Context, query *service.SessionQuery) (*service.SessionQueryResult, error) {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	if query.Token != "" {
		session, exists := dl.sessions[query.Token]
		if !exists {
			return nil, service.ErrSessionNotExist
		}
		if !checkSession(session, query) {
			return &service.SessionQueryResult{}, nil
		}
		return &service.SessionQueryResult{
			Sessions: []*service.Session{session},
			Count:    1,
		}, nil
	}

	sessions := make([]*service.Session, 0, query.Limit)
	var offsetCounter int
	for _, session := range dl.sessions {
		if !checkSession(session, query) {
			continue
		}

		if offsetCounter >= query.Offset {
			sessions = append(sessions, session)
		}
		offsetCounter++

		if query.Limit != 0 && len(sessions) >= query.Limit {
			break
		}
	}

	result := service.SessionQueryResult{
		Count: len(sessions),
	}

	if !query.Count {
		result.Sessions = sessions
	}

	return &result, nil
}

func (dl *InMemSessionDataLayer) Update(ctx context.Context, oldSession *service.Session, newSession *service.Session) (*service.Session, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	if oldSession.Token != newSession.Token {
		return nil, service.ErrCannotChangeDataId
	}

	existing, exists := dl.sessions[oldSession.Token]
	if !exists {
		return nil, service.ErrSessionNotExist
	}

	if existing.Token != oldSession.Token {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existing.OwnerID != oldSession.OwnerID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existing.Expired != oldSession.Expired {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !existing.Issued.Equal(oldSession.Issued) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !existing.Expires.Equal(oldSession.Expires) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	dl.sessions[newSession.Token] = newSession

	return newSession, nil
}

type InMemPostDataLayer struct {
	posts   map[int64]*service.Post
	counter int64

	mu sync.RWMutex
}

func NewInMemPostDataLayer() *InMemPostDataLayer {
	return &InMemPostDataLayer{
		posts: make(map[int64]*service.Post),
	}
}

type postsSave struct {
	Posts   map[int64]*service.Post
	Counter int64
}

func NewInMemPostDataLayerFromJSON(r io.Reader) (*InMemPostDataLayer, error) {
	decoded := postsSave{}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading from r: %w", err)
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("unmarshaling json: %w", err)
	}

	return &InMemPostDataLayer{
		posts:   decoded.Posts,
		counter: decoded.Counter,
	}, nil
}

func (dl *InMemPostDataLayer) Save(w io.Writer) error {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	encoded, err := json.Marshal(postsSave{Posts: dl.posts, Counter: dl.counter})
	if err != nil {
		return fmt.Errorf("marshaling data layer to json: %w", err)
	}
	if _, err := w.Write(encoded); err != nil {
		return fmt.Errorf("while writing marshaled data layer: %w", err)
	}

	return nil
}

func (dl *InMemPostDataLayer) Create(ctx context.Context, details *service.CreatePostParams) (*service.Post, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	dl.counter++

	post := &service.Post{
		ID:       dl.counter,
		Content:  details.Content,
		Posted:   time.Now(),
		AuthorID: details.AuthorId,
		BoardID:  details.BoardID,
	}

	dl.posts[post.ID] = post
	return post, nil
}

func checkPost(post *service.Post, query *service.PostQuery) bool {
	if query.PostId != 0 && post.ID != query.PostId {
		return false
	}

	if query.BoardId != "" && post.BoardID != query.BoardId {
		return false
	}

	if query.AuthorId != 0 && post.AuthorID != query.AuthorId {
		return false
	}

	if !query.After.IsZero() && post.Posted.Before(query.After) {
		return false
	}

	if !query.Before.IsZero() && post.Posted.After(query.Before) {
		return false
	}

	if query.Keywords != "" {
		var met bool
		for keyword := range strings.SplitSeq(query.Keywords, " ") {
			if bytes.Contains(post.Content, []byte(strings.ToLower(keyword))) {
				fmt.Println("met!", keyword)
				met = true
			}
		}

		return met
	}

	return true
}

func (dl *InMemPostDataLayer) Query(ctx context.Context, query *service.PostQuery) (*service.PostQueryResult, error) {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	if query.PostId != 0 {
		post, exists := dl.posts[query.PostId]
		if !exists {
			return nil, service.ErrPostNotFound
		}
		if !checkPost(post, query) {
			return &service.PostQueryResult{}, nil
		}
		return &service.PostQueryResult{
			Posts: []*service.Post{post},
			Count: 1,
		}, nil
	}

	posts := make([]*service.Post, 0)
	var offsetCounter int
	for i := range dl.counter {
		post, exists := dl.posts[i]
		if !exists {
			continue
		}

		if !checkPost(post, query) {
			continue
		}

		if offsetCounter >= query.Offset {
			posts = append(posts, post)
		}
		offsetCounter++

		if query.Limit != 0 && len(posts) >= query.Limit {
			break
		}
	}

	result := service.PostQueryResult{
		Count: len(posts),
	}

	if !query.Count {
		result.Posts = posts
	}

	return &result, nil
}

func (dl *InMemPostDataLayer) Update(ctx context.Context, oldPost *service.Post, newPost *service.Post) (*service.Post, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	if oldPost.ID != newPost.ID {
		return nil, service.ErrCannotChangeDataId
	}

	existingPost, exists := dl.posts[oldPost.ID]
	if !exists {
		return nil, service.ErrPostNotFound
	}

	if existingPost.ID != oldPost.ID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingPost.AuthorID != oldPost.AuthorID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingPost.BoardID != oldPost.BoardID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !existingPost.Posted.Equal(oldPost.Posted) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if !bytes.Equal(existingPost.Content, oldPost.Content) {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	dl.posts[newPost.ID] = newPost

	return newPost, nil
}

type InMemBoardDataLayer struct {
	boards map[string]*service.Board
	mu     sync.RWMutex
}

func NewInMemBoardDataLayer() *InMemBoardDataLayer {
	return &InMemBoardDataLayer{
		boards: make(map[string]*service.Board),
	}
}

func (dl *InMemBoardDataLayer) Create(ctx context.Context, details *service.CreateBoardParams) (*service.Board, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	if _, exists := dl.boards[details.Id]; exists {
		return nil, service.ErrBoardExist
	}

	board := &service.Board{
		ID:          details.Id,
		Name:        details.Name,
		Description: details.Description,
		Category:    details.Category,
	}

	dl.boards[board.ID] = board

	return board, nil
}

func checkBoard(board *service.Board, query *service.BoardQuery) bool {
	if query.BoardId != "" && board.ID != query.BoardId {
		return false
	}
	if query.Category != "" && board.Category != query.Category {
		return false
	}

	if query.SearchName != "" {
		if !strings.Contains(board.Name, query.SearchName) {
			return false
		}
	}

	if query.SearchDescription != "" {
		if !strings.Contains(board.Description, query.SearchDescription) {
			return false
		}
	}

	return true
}

func (dl *InMemBoardDataLayer) Query(ctx context.Context, query *service.BoardQuery) (*service.BoardQueryResult, error) {
	dl.mu.RLock()
	defer dl.mu.RUnlock()

	if query.BoardId != "" {
		board, exists := dl.boards[query.BoardId]
		if !exists {
			return nil, service.ErrBoardNotExist
		}
		if !checkBoard(board, query) {
			return &service.BoardQueryResult{}, nil
		}
		return &service.BoardQueryResult{
			Boards: []*service.Board{board},
			Count:  1,
		}, nil
	}

	boards := make([]*service.Board, 0, query.Limit)
	var offsetCounter int
	for _, board := range dl.boards {
		if !checkBoard(board, query) {
			continue
		}

		if offsetCounter >= query.Offset {
			boards = append(boards, board)
		}
		offsetCounter++

		if query.Limit != 0 && len(boards) >= query.Limit {
			break
		}
	}

	result := service.BoardQueryResult{
		Count: len(boards),
	}

	if !query.Count {
		result.Boards = boards
	}

	return &result, nil
}

func (dl *InMemBoardDataLayer) Update(ctx context.Context, oldBoard *service.Board, newBoard *service.Board) (*service.Board, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	// Should be changeable, but it isn't for now.
	if oldBoard.ID != newBoard.ID {
		return nil, service.ErrCannotChangeDataId
	}

	existingBoard, exists := dl.boards[oldBoard.ID]
	if !exists {
		return nil, service.ErrBoardNotExist
	}

	if existingBoard.ID != oldBoard.ID {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingBoard.Name != oldBoard.Name {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	if existingBoard.Description != oldBoard.Description {
		return nil, service.ErrExistingAndOldDataMismatch
	}
	if existingBoard.Category != oldBoard.Category {
		return nil, service.ErrExistingAndOldDataMismatch
	}

	dl.boards[newBoard.ID] = newBoard
	return newBoard, nil
}
