package handler

import (
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"yapp/component"
	"yapp/ent"
)

func ViewPost(ctx *Context) error {
	uuid, err := uuid.Parse(ctx.R.PathValue("uuid"))
	if err != nil {
		return NewError("Malformed Post UUID", http.StatusBadRequest)
	}

	p, err := ctx.S.DB.Post.Get(ctx.R.Context(), uuid)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}

		return NewError("Post Not Found", http.StatusNotFound)
	}

	author, err := p.QueryAuthor().Only(ctx.R.Context())
	if err != nil {
		return err
	}

	authorName := author.DisplayName
	if authorName == "" {
		authorName = author.Username
	}

	c := component.PostPage(authorName, string(p.Content), p.Creation)
	if err := c.Render(ctx.W); err != nil {
		return err
	}

	return nil
}

func ViewMakePost(ctx *Context) error {
	c := component.MakePostPage()

	return c.Render(ctx.W)
}

func ViewPostList(ctx *Context) error {
	posts, err := ctx.S.DB.Post.Query().All(ctx.R.Context())
	if err != nil {
		return err
	}

	arguments := make([]component.PostArgument, len(posts))

	for i, p := range posts {
		author, err := p.QueryAuthor().Only(ctx.R.Context())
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

func PostPost(ctx *Context) error {
	content := ctx.R.FormValue("content")

	author, err := ctx.S.DB.User.Create().
		SetUsername(strconv.FormatUint(rand.Uint64(), 10)).
		SetPasswordHash([]byte("test")).
		Save(ctx.R.Context())
	if err != nil {
		return err
	}

	p, err := ctx.S.DB.Post.Create().
		SetContent([]byte(content)).
		SetAuthor(author).
		Save(ctx.R.Context())
	if err != nil {
		return err
	}

	http.Redirect(ctx.W, ctx.R, "/post/"+p.ID.String(), http.StatusMovedPermanently)

	return nil
}
