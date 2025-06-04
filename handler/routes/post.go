package routes

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"yapp/ent"
	"yapp/handler"
	"yapp/handler/component"
)

var (
	ErrMalformedPostID = errors.New("malformed post id")
	ErrPostNotFound    = errors.New("post not found")
)

func ViewPost(ctx *handler.Context) error {
	uuid, err := uuid.Parse(ctx.R.PathValue("uuid"))
	if err != nil {
		return ErrMalformedPostID
	}

	p, err := ctx.S.ORM.Post.Get(ctx, uuid)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}

		return ErrPostNotFound
	}

	author, err := p.QueryAuthor().Only(ctx)
	if err != nil {
		return err
	}

	props := component.PostProps{
		Content:           string(p.Content),
		AuthorDisplayName: author.DisplayName,
		AuthorUsername:    author.Username,
		PostedWhen:        p.Creation,
	}

	_, err = ctx.LoadSession()
	if err == nil {
		user, err := ctx.User()
		if err != nil {
			return err
		}
		props.Navbar = component.NavbarProps{
			LoggedIn:    true,
			Username:    user.Username,
			DisplayName: user.DisplayName,
		}
	} else if !errors.Is(err, handler.ErrShouldReauth) && !errors.Is(err, handler.ErrNotLoggedIn) {
		return err
	}

	c := component.PostPage(props)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewMakePost(ctx *handler.Context) error {
	c := component.MakePostPage()

	return c.Render(ctx.W)
}

func ViewPostList(ctx *handler.Context) error {
	posts, err := ctx.S.ORM.Post.Query().All(ctx)
	if err != nil {
		return err
	}

	arguments := make([]component.PostArgument, len(posts))

	for i, p := range posts {
		author, err := p.QueryAuthor().Only(ctx)
		if err != nil {
			return err
		}

		authorName := author.DisplayName
		if authorName == "" {
			authorName = author.Username
		}

		arguments[i] = component.PostArgument{
			AuthorName: authorName,
			Content:    string(p.Content),
			Link:       "/post/" + p.ID.String(),
		}
	}

	c := component.PostList(arguments)

	return c.Render(ctx.W)
}

func PostPost(ctx *handler.Context) error {
	content := ctx.R.FormValue("content")
	_, err := ctx.LoadSession()
	if err != nil {
		return err
	}

	author, err := ctx.User()
	if err != nil {
		return err
	}

	p, err := ctx.S.ORM.Post.Create().
		SetContent([]byte(content)).
		SetAuthor(author).
		Save(ctx)
	if err != nil {
		return err
	}

	http.Redirect(ctx.W, ctx.R, "/post/"+p.ID.String(), http.StatusMovedPermanently)

	return nil
}
