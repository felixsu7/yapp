package routes

import (
	"database/sql"
	"errors"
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
	id, err := strconv.ParseInt(ctx.R.PathValue("id"), 10, 32)
	if err != nil {
		return ErrMalformedPostID
	}

	post, err := models.FindPost(ctx, ctx.Store, int32(id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPostNotFound
		}

		return err
	}

	author, err := models.FindUser(ctx, ctx.Store, post.Author)
	if err != nil {
		return err
	}

	props := ui.PostProps{
		Content:           string(post.Content),
		AuthorDisplayName: author.DisplayName.V,
		AuthorUsername:    author.Username,
		PostedWhen:        post.Creation,
	}

	if ctx.LoggedIn() {
		user, err := ctx.User()
		if err != nil {
			return err
		}
		props.Navbar = ui.NavbarProps{
			LoggedIn:    true,
			Username:    user.Username,
			DisplayName: user.DisplayName.V,
		}

	}
	c := ui.PostPage(props)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewMakePost(ctx *handler.Context) error {
	if !ctx.LoggedIn() {
		return handler.ErrNotLoggedIn
	}
	c := ui.MakePostPage()

	return c.Render(ctx.W)
}

func ViewPostList(ctx *handler.Context) error {
	posts, err := models.Posts.Query().All(ctx, ctx.Store)
	if err != nil {
		return err
	}

	arguments := make([]ui.PostArgument, len(posts))

	for idx, post := range posts {
		author, err := models.FindUser(ctx, ctx.Store, post.Author)
		if err != nil {
			return err
		}

		authorName := author.DisplayName.V
		if authorName == "" {
			authorName = author.Username
		}

		arguments[idx] = ui.PostArgument{
			AuthorName: authorName,
			Content:    string(post.Content),
			Link:       "/post/" + strconv.FormatInt(int64(post.ID), 10),
		}
	}

	c := ui.PostList(arguments)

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
