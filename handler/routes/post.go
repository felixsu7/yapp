package routes

import (
	"errors"
	"net/http"
	"yapp/ent"
	"yapp/handler"
	"yapp/handler/ui"

	"github.com/google/uuid"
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

	props := ui.PostProps{
		Content:           string(p.Content),
		AuthorDisplayName: author.DisplayName,
		AuthorUsername:    author.Username,
		PostedWhen:        p.Creation,
	}

	user, err := ctx.User()
	if err != nil {
		return err
	}
	props.Navbar = ui.NavbarProps{
		LoggedIn:    true,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}

	c := ui.PostPage(props)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewMakePost(ctx *handler.Context) error {
	c := ui.MakePostPage()

	return c.Render(ctx.W)
}

func ViewPostList(ctx *handler.Context) error {
	posts, err := ctx.S.ORM.Post.Query().All(ctx)
	if err != nil {
		return err
	}

	arguments := make([]ui.PostArgument, len(posts))

	for i, p := range posts {
		author, err := p.QueryAuthor().Only(ctx)
		if err != nil {
			return err
		}

		authorName := author.DisplayName
		if authorName == "" {
			authorName = author.Username
		}

		arguments[i] = ui.PostArgument{
			AuthorName: authorName,
			Content:    string(p.Content),
			Link:       "/post/" + p.ID.String(),
		}
	}

	c := ui.PostList(arguments)

	return c.Render(ctx.W)
}

func PostPost(ctx *handler.Context) error {
	content := ctx.R.FormValue("content")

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
