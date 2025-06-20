package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrExistingAndOldPostMismatch = errors.New("existing and old post mismatch")
	ErrCannotChangePostId         = errors.New("cannot change post id")
)

type InMemPostService struct {
	posts   map[int64]*Post
	counter int64

	mu sync.RWMutex
}

func NewInMemPostService() *InMemPostService {
	return &InMemPostService{
		posts: make(map[int64]*Post),
	}
}

func (ps *InMemPostService) Create(ctx context.Context, details *CreatePostParams) (*Post, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ps.counter++

	post := Post{
		ID:       ps.counter,
		Content:  details.Content,
		Posted:   time.Now(),
		AuthorID: details.AuthorId,
		BoardID:  details.BoardID,
	}

	ps.posts[post.ID] = &post
	return &post, nil
}

func checkPost(post *Post, query *PostQuery) bool {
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

func (ps *InMemPostService) Query(ctx context.Context, query *PostQuery) (*PostQueryResult, error) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	if query.PostId != 0 {
		post, exists := ps.posts[query.PostId]
		if !exists {
			return nil, ErrPostNotFound
		}
		if !checkPost(post, query) {
			return &PostQueryResult{}, nil
		}
		return &PostQueryResult{
			Posts: []*Post{post},
			Count: 1,
		}, nil
	}

	posts := make([]*Post, 0)
	var offsetCounter int
	counter := int64(1)
	var existingPostsCounter int
	for existingPostsCounter < len(ps.posts) {

		post, exists := ps.posts[counter]
		if !exists {
			continue
		}
		existingPostsCounter++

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

	result := PostQueryResult{
		Count: len(posts),
	}

	if !query.Count {
		result.Posts = posts
	}

	return &result, nil
}

func (ps *InMemPostService) Update(ctx context.Context, oldPost *Post, newPost *Post) (*Post, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if oldPost.ID != newPost.ID {
		return nil, ErrCannotChangePostId
	}

	existingPost, exists := ps.posts[oldPost.ID]
	if !exists {
		return nil, ErrPostNotFound
	}

	if existingPost.ID != oldPost.ID {
		return nil, ErrExistingAndOldPostMismatch
	}

	if existingPost.AuthorID != oldPost.AuthorID {
		return nil, ErrExistingAndOldPostMismatch
	}

	if existingPost.BoardID != oldPost.BoardID {
		return nil, ErrExistingAndOldPostMismatch
	}

	if !existingPost.Posted.Equal(oldPost.Posted) {
		return nil, ErrExistingAndOldPostMismatch
	}

	if !bytes.Equal(existingPost.Content, oldPost.Content) {
		return nil, ErrExistingAndOldPostMismatch
	}

	ps.posts[newPost.ID] = newPost

	return newPost, nil
}
