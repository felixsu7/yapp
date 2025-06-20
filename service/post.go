package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"yapp/queries"
)

type Post struct {
	ID       int64
	Content  []byte
	Posted   time.Time
	AuthorID int64
	BoardID  string
}

func loadPost(rawPost queries.Post) Post {
	return Post{
		ID:       rawPost.ID,
		Content:  rawPost.Content,
		Posted:   rawPost.PostedAt,
		AuthorID: rawPost.AuthorID,
		BoardID:  rawPost.BoardID,
	}
}

type PostService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config
	cache   map[int64]*Post
}

func NewPostService(db *sql.DB, config *Config) (*PostService, error) {
	return &PostService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[int64]*Post),
	}, nil
}

type NewPost struct {
	Content []byte
	BoardID string
}

func (ps *PostService) Create(ctx context.Context, author *User, post *NewPost) (*Post, error) {
	rawPost, err := ps.queries.CreatePost(ctx, queries.CreatePostParams{
		Content:    post.Content,
		PostedAt:   time.Now(),
		AuthorID:   author.ID,
		BoardID:    "index",
		ReplyingTo: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("CreatePost query: %w", err)
	}

	newPost := loadPost(rawPost)
	return &newPost, nil
}

func (ps *PostService) GetByID(ctx context.Context, id int64) (*Post, error) {
	rawPost, err := ps.queries.GetPostById(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetPostById query: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPostNotFound
	}

	post := loadPost(rawPost)
	return &post, nil
}

type PostFilter struct {
	BoardID string
	Limit   int
	Offset  int
	// SortOption ???
}

func (ps *PostService) GetMany(ctx context.Context, filter *PostFilter) ([]*Post, error) {
	if filter.Offset < 0 || filter.Limit < 0 {
		return nil, errors.Join(ErrBadForm, ErrInvalidLimitOffset)
	}

	rawPosts, err := ps.queries.PaginateNewestPosts(ctx, queries.PaginateNewestPostsParams{
		BoardID: filter.BoardID,
		Limit:   int64(filter.Limit),
		Offset:  int64(filter.Offset),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("PaginateNewestPosts query: %w", err)
	}

	posts := make([]*Post, len(rawPosts))
	for i, rawPost := range rawPosts {
		post := loadPost(rawPost)
		posts[i] = &post
	}

	return posts, nil
}

func (ps *PostService) PostCount(ctx context.Context, boardID string) (int, error) {
	count, err := ps.queries.PostCount(ctx, boardID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("PostCount query: %w", err)
	}

	return int(count), nil
}

func (ps *PostService) Close() error {
	return ErrNotImplemented
}
