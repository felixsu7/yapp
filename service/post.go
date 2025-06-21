package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"yapp"
	"yapp/service/datalayer/queries"
)

type Post struct {
	ID       int64
	Content  []byte
	Posted   time.Time
	AuthorID int64
	BoardID  string
}

type CreatePostParams struct {
	Content  []byte
	BoardID  string
	AuthorId int64
	ReplyTo  int64
}

type PostQuery struct {
	PostId   int64
	BoardId  string
	AuthorId int64

	Limit  int
	Offset int

	Keywords string

	Before time.Time
	After  time.Time

	Count bool
}

type PostQueryResult struct {
	Posts []*Post
	Count int
}

func (r PostQueryResult) One() *Post {
	if len(r.Posts) == 0 {
		return nil
	}

	return r.Posts[0]
}

type PostDataLayer interface {
	Create(ctx context.Context, details *CreatePostParams) (*Post, error) // TODO Possibly take this out and make users use Update instead, basically a flexible Upsert.
	Query(ctx context.Context, query *PostQuery) (*PostQueryResult, error)
	Update(ctx context.Context, oldPost *Post, newPost *Post) (*Post, error)
}

type PostService struct {
	config *yapp.Config
	data   PostDataLayer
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

func NewPostService(data PostDataLayer, config *yapp.Config) *PostService {
	return &PostService{
		config: config,
		data:   data,
	}
}

func (ps *PostService) NewPost(ctx context.Context, author *User, post *CreatePostParams) (*Post, error) {
	newPost, err := ps.data.Create(ctx, &CreatePostParams{
		Content:  post.Content,
		BoardID:  "index",
		AuthorId: author.ID,
		ReplyTo:  0,
	})
	if err != nil {
		return nil, fmt.Errorf("CreatePost query: %w", err)
	}

	return newPost, nil
}

func (ps *PostService) GetByID(ctx context.Context, id int64) (*Post, error) {
	query, err := ps.data.Query(ctx, &PostQuery{
		PostId: id,
	})
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("GetPostById query: %w", err)
	}

	return query.One(), err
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
	query, err := ps.data.Query(ctx, &PostQuery{
		BoardId: filter.BoardID,
		Limit:   filter.Limit,
		Offset:  filter.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("PaginateNewestPosts query: %w", err)
	}

	return query.Posts, nil
}

func (ps *PostService) PostCount(ctx context.Context, boardID string) (int, error) {
	query, err := ps.data.Query(ctx, &PostQuery{
		BoardId: boardID,
		Count:   true,
	})
	if err != nil {
		return 0, fmt.Errorf("PostCount query: %w", err)
	}

	return query.Count, nil
}

func (ps *PostService) Close() error {
	return ErrNotImplemented
}
