package routes

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"yapp/handler"
	"yapp/handler/ui"
	"yapp/models"
	"yapp/store"
)

var ErrMalformedPageIndex = errors.New("malformed page index")

func ViewPost(ctx *handler.Context) error {
	user, err := ctx.User()
	if err != nil && !errors.Is(err, handler.ErrSessionNotLoaded) {
		return err
	}
	currentUserProps := ui.FromUser(user)

	postID, err := strconv.ParseInt(ctx.R.PathValue("id"), 10, 64)
	if err != nil {
		return store.ErrMalformedPostID
	}

	post, err := ctx.Store.Post(ctx, int(postID))
	if err != nil {
		return err
	}

	postProps := ui.FromPost(post.R.AuthorUser, post)

	c := ui.PostPage(currentUserProps, postProps)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewNewPost(ctx *handler.Context) error {
	user, err := ctx.User()
	if err != nil {
		return err
	}

	props := ui.FromUser(user)
	c := ui.NewPostPage(props)

	return c.Render(ctx.W)
}

func ViewPostList(ctx *handler.Context) error {
	user, err := ctx.User()
	if err != nil && !errors.Is(err, handler.ErrSessionNotLoaded) {
		return err
	}
	navbarProps := ui.FromUser(user)

	var pageIdx int

	if ctx.R.PathValue("index") != "" {
		pageIdx, err = strconv.Atoi(ctx.R.PathValue("index"))
		if err != nil {
			return ErrMalformedPageIndex
		}
		if pageIdx < 0 {
			return ErrMalformedPageIndex
		}
	} else {
		pageIdx = 0
	}

	posts, err := ctx.Store.PaginatePost(ctx, store.PostPaginator{
		Limit:   10,
		Offset:  pageIdx * 10,
		BoardID: 1,
	})
	if err != nil {
		return err
	}

	arguments := make([]ui.PostProps, len(posts))

	for idx, post := range posts {
		author := post.R.AuthorUser
		arguments[idx] = ui.FromPost(author, post)
	}

	// TEMPOARY
	maxIndex, err := models.Posts.Query(models.SelectWhere.Posts.BoardID.EQ(1)).Count(ctx, ctx.Store)
	if err != nil {
		return err
	}
	c := ui.PostList(navbarProps, arguments, pageIdx, int(math.Ceil(float64(maxIndex)/10)))

	return c.Render(ctx.W)
}

func PostPost(ctx *handler.Context) error {
	author, err := ctx.User()
	if err != nil {
		return err
	}

	content := ctx.R.FormValue("content")

	post, err := ctx.Store.NewPost(ctx, author, store.PostForm{
		Content: []byte(content),
	})
	if err != nil {
		return err
	}

	postID := strconv.FormatInt(int64(post.ID), 10)

	http.Redirect(ctx.W, ctx.R, "/post/"+postID, http.StatusMovedPermanently)

	return nil
}
