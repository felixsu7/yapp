package store

import (
	"errors"
)

var (
	ErrMalformedPostID = errors.New("malformed post id")
	ErrPostNotFound    = errors.New("post not found")
	ErrInvalidOptions  = errors.New("invalid options")
)

//
// type SortOptions int
//
// const (
// 	SortNewest SortOptions = iota
// )
//
// type PostForm struct {
// 	Content []byte
// }
//
// type PostPaginator struct {
// 	BoardID int
// 	Limit   int
// 	Offset  int
// 	Sort    SortOptions
// }
//
// func (s *Store) NewPost(ctx context.Context, author *models.User, form PostForm) (*models.Post, error) {
// 	now := time.Now()
// 	boardID := int32(1)
//
// 	post, err := models.Posts.Insert(&models.PostSetter{
// 		Content:  &form.Content,
// 		PostedAt: &now,
// 		AuthorID: &author.ID,
// 		BoardID:  &boardID,
// 	}).One(ctx, s)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	if err := post.LoadAuthorUser(ctx, s); err != nil {
// 		return nil, err
// 	}
//
// 	return post, nil
// }
//
// func (s *Store) Post(ctx context.Context, postID int) (*models.Post, error) {
// 	if postID < 1 || postID > math.MaxInt32 {
// 		return nil, ErrMalformedPostID
// 	}
//
// 	post, err := models.Posts.Query(models.SelectWhere.Posts.ID.EQ(int32(postID)), models.Preload.Post.AuthorUser()).One(ctx, s)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, ErrPostNotFound
// 		}
//
// 		return nil, err
// 	}
//
// 	return post, nil
// }
//
// func (s *Store) PaginatePost(ctx context.Context, options PostPaginator) ([]*models.Post, error) {
// 	if options.Offset < 0 || options.Limit < 0 {
// 		return nil, ErrInvalidOptions
// 	}
//
// 	posts, err := models.Posts.Query(models.Preload.Post.AuthorUser(), models.SelectWhere.Posts.BoardID.EQ(int32(options.BoardID)), sm.Limit(options.Limit), sm.Offset(options.Offset)).All(ctx, s)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, nil
// 		}
// 		return nil, err
// 	}
//
// 	return posts, nil
// }
