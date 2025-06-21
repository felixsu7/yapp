package datalayer

import (
	"bytes"
	"context"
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

func NewInMemUserDataLayer() *InMemUserDataLayer {
	return &InMemUserDataLayer{
		users: make(map[int64]*service.User),
	}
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
	counter := int64(1)
	for range dl.counter {
		user, exists := dl.users[counter]
		if !exists {
			continue
		}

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
		counter++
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

func NewInMemSessionDataLayer() *InMemSessionDataLayer {
	return &InMemSessionDataLayer{
		sessions: make(map[string]*service.Session),
	}
}

func (dl *InMemSessionDataLayer) Create(ctx context.Context, details *service.CreateSessionParams) (*service.Session, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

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
		content := string(post.Content)
		for keyword := range strings.SplitSeq(query.Keywords, " ") {
			if !strings.Contains(content, keyword) {
				return false
			}
		}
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
	counter := int64(1)
	for range dl.counter {
		post, exists := dl.posts[counter]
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
		counter++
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
}

func NewInMemBoardDataLayer() *InMemBoardDataLayer {
	return &InMemBoardDataLayer{
		boards: make(map[string]*service.Board),
	}
}

func (inmemboarddatalayer *InMemBoardDataLayer) Create(ctx context.Context, details *service.CreateBoardParams) (*service.Board, error) {
	panic("not implemented") // TODO: Implement
}

func (inmemboarddatalayer *InMemBoardDataLayer) Query(ctx context.Context, query *service.BoardQuery) (*service.BoardQueryResult, error) {
	panic("not implemented") // TODO: Implement
}

func (inmemboarddatalayer *InMemBoardDataLayer) Update(ctx context.Context, oldBoard *service.Board, newBoard *service.Board) (*service.Board, error) {
	panic("not implemented") // TODO: Implement
}
