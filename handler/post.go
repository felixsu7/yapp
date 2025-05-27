package handler

import (
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"yapp"
	"yapp/component"
	"yapp/database"
	"yapp/ent"
)

func ViewPost(w http.ResponseWriter, r *http.Request, db *database.Database) error {
	uuid, err := uuid.Parse(chi.URLParam(r, "uuid"))
	if err != nil {
		return yapp.NewError("Malformed Post UUID", http.StatusBadRequest)
	}

	p, err := db.Client.Post.Get(r.Context(), uuid)
	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}

		return yapp.NewError("Post Not Found", http.StatusNotFound)
	}

	author, err := p.QueryAuthor().Only(r.Context())
	if err != nil {
		return err
	}

	authorName := author.DisplayName
	if authorName == "" {
		authorName = author.Username
	}

	c := component.PostPage(authorName, string(p.Content), p.Creation)
	if err := c.Render(w); err != nil {
		return err
	}

	return nil
}

func ViewMakePost(w http.ResponseWriter, r *http.Request, db *database.Database) error {
	c := component.MakePostPage()

	return c.Render(w)
}

func ViewPostList(w http.ResponseWriter, r *http.Request, db *database.Database) error {
	posts, err := db.Client.Post.Query().All(r.Context())
	if err != nil {
		return err
	}

	arguments := make([]component.PostArgument, len(posts))

	for i, p := range posts {
		author, err := p.QueryAuthor().Only(r.Context())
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

	return c.Render(w)
}

func PostPost(w http.ResponseWriter, r *http.Request, db *database.Database) error {
	content := r.FormValue("content")

	author, err := db.Client.User.Create().
		SetUsername(strconv.FormatUint(rand.Uint64(), 10)).
		SetPasswordHash([]byte("test")).
		Save(r.Context())
	if err != nil {
		return err
	}

	p, err := db.Client.Post.Create().
		SetContent([]byte(content)).
		SetAuthor(author).
		Save(r.Context())
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/post/"+p.ID.String(), http.StatusMovedPermanently)

	return nil
}
