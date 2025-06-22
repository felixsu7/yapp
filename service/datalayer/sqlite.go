package datalayer

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"yapp/service"
	"yapp/service/datalayer/queries"
)

type SqlitePostDataLayer struct {
	db      *sql.DB
	queries *queries.Queries

	mu sync.RWMutex
}

func loadPost(rawPost queries.Post) service.Post {
	return service.Post{
		ID:       rawPost.ID,
		Content:  rawPost.Content,
		Posted:   rawPost.PostedAt,
		AuthorID: rawPost.AuthorID,
		BoardID:  rawPost.BoardID,
	}
}

func (dl *SqlitePostDataLayer) Create(ctx context.Context, details *service.CreatePostParams) (*service.Post, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	rawPost, err := dl.queries.CreatePost(ctx, queries.CreatePostParams{
		Content:    details.Content,
		PostedAt:   time.Now(),
		AuthorID:   details.AuthorId,
		BoardID:    details.BoardID,
		ReplyingTo: details.ReplyTo,
	})
	if err != nil {
		return nil, fmt.Errorf("sqlite create post: %w", err)
	}

	post := loadPost(rawPost)
	return &post, nil
}

func (dl *SqlitePostDataLayer) Query(ctx context.Context, query *service.PostQuery) (*service.PostQueryResult, error) {
	panic("not implemented") // TODO: Implement
}

func (sqlitepostdatalayer *SqlitePostDataLayer) Update(ctx context.Context, oldPost *service.Post, newPost *service.Post) (*service.Post, error) {
	panic("not implemented") // TODO: Implement
}
