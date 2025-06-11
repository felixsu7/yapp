package routes

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"
	"yapp/handler"
	"yapp/handler/ui"
	"yapp/models"
)

var (
	ErrMalformedPostID = errors.New("malformed post id")
	ErrPostNotFound    = errors.New("post not found")
)

func ViewPost(ctx *handler.Context) error {
	postID, err := strconv.ParseInt(ctx.R.PathValue("id"), 10, 64)
	if err != nil {
		return ErrMalformedPostID
	}
	if postID < 1 || postID > math.MaxInt32 {
		return ErrMalformedPostID
	}

	post, err := models.Posts.Query(models.SelectWhere.Posts.ID.EQ(int32(postID)), models.Preload.Post.AuthorUser()).One(ctx, ctx.Store)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPostNotFound
		}

		return err
	}

	author := post.R.AuthorUser

	postProps := ui.FromPost(author, post)
	user, err := ctx.User()
	if err != nil {
		return err
	}
	currentUserProps := ui.FromUser(user)

	c := ui.PostPage(currentUserProps, postProps)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewNewPost(ctx *handler.Context) error {
	if !ctx.LoggedIn() {
		return handler.ErrNotLoggedIn
	}

	user, err := ctx.User()
	if err != nil {
		return err
	}

	props := ui.FromUser(user)
	c := ui.NewPostPage(props)

	return c.Render(ctx.W)
}

func ViewPostList(ctx *handler.Context) error {
	posts, err := models.Posts.Query(models.Preload.Post.AuthorUser()).All(ctx, ctx.Store)
	if err != nil {
		return err
	}

	arguments := make([]ui.PostProps, len(posts))

	user, err := ctx.User()
	if err != nil && !errors.Is(err, handler.ErrSessionNotLoaded) {
		return err
	}

	navbarProps := ui.FromUser(user)
	for idx, post := range posts {
		author := post.R.AuthorUser
		arguments[idx] = ui.FromPost(author, post)
	}

	c := ui.PostList(navbarProps, arguments)

	return c.Render(ctx.W)
}

func PostPost(ctx *handler.Context) error {
	content := []byte(ctx.R.FormValue("content"))

	author, err := ctx.User()
	if err != nil {
		return err
	}

	now := time.Now()
	var visibility int32

	post, err := models.Posts.Insert(&models.PostSetter{
		Content:    &content,
		Creation:   &now,
		Author:     &author.ID,
		Visibility: &visibility,
	}).One(ctx, ctx.Store)
	if err != nil {
		return err
	}

	postID := strconv.FormatInt(int64(post.ID), 10)

	http.Redirect(ctx.W, ctx.R, "/post/"+postID, http.StatusMovedPermanently)

	return nil
}
