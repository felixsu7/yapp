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

	p, err := ctx.S.ORM.Post.Get(ctx, uuid)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}

		return NewError("Post Not Found", http.StatusNotFound)
	}

	author, err := p.QueryAuthor().Only(ctx)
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

func PostPost(ctx *Context) error {
	content := ctx.R.FormValue("content")

	author, err := ctx.S.ORM.User.Create().
		SetUsername(strconv.FormatUint(rand.Uint64(), 10)).
		SetPasswordHash([]byte("test")).
		Save(ctx)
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
