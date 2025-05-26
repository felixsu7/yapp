package router

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"yapp/components"
	"yapp/models"
)

func viewPost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	pID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		http.Error(w, "bad page id", http.StatusBadRequest)

		return
	}

	p := models.NewPost(models.PostID(pID))

	err = p.Load(r.Context(), nil)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			internalServerError(w, err)

			return
		}

		http.Error(w, fmt.Sprintf("page with id %d not found", p.ID), http.StatusNotFound)

		return
	}

	author := "id:" + strconv.FormatUint(uint64(p.AuthorID), 10)

	c := components.PostPage(author, string(p.Content), p.CreationTime)

	err = c.Render(w)
	if err != nil {
		internalServerError(w, err)
	}
}

func viewMakePost(w http.ResponseWriter, r *http.Request) {
	c := components.MakePostPage()

	err := c.Render(w)
	if err != nil {
		internalServerError(w, err)
	}
}

func viewPostList(w http.ResponseWriter, r *http.Request) {
	files, err := filepath.Glob("data/posts/post_*.json")
	if err != nil {
		internalServerError(w, err)

		return
	}

	for i, name := range files {
		suffixTrimmed := strings.TrimSuffix(name, ".json")
		files[i] = strings.TrimPrefix(suffixTrimmed, "data/posts/post_")
	}

	posts := make([]*models.Post, len(files))
	for i := range posts {
		pID, err := strconv.ParseUint(files[i], 10, 64)
		if err != nil {
			internalServerError(w, err)

			return
		}

		p := models.NewPost(models.PostID(pID))

		err = p.Load(r.Context(), nil)
		if err != nil {
			internalServerError(w, err)

			return
		}

		posts[i] = &p
	}

	c := components.PostList(posts)

	err = c.Render(w)
	if err != nil {
		internalServerError(w, err)
	}
}

func postPost(w http.ResponseWriter, r *http.Request) {
	id := time.Now().UnixNano()

	p := models.NewPost(models.PostID(id))

	content := r.FormValue("content")

	p.Content = []byte(content)
	p.AuthorID = models.UserID(rand.IntN(100)) // TODO get author from, somewhere...

	err := p.Validate(r.Context())
	if err != nil {
		internalServerError(w, err)

		return
	}

	err = p.Save(r.Context(), nil)
	if err != nil {
		internalServerError(w, err)

		return
	}

	http.Redirect(w, r, "/post/"+strconv.FormatInt(id, 10), http.StatusMovedPermanently)
}
