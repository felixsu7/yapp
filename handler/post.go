package handler

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"yapp"
	"yapp/handler/ui"
	"yapp/service"
)

var ErrMalformedPageIndex = errors.New("malformed page index")

func ViewPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := MaybeGetSession(w, r, services)
		if !ok {
			return
		}

		var currentUserProps ui.SessionProps
		if session != nil {
			user, err := services.User.GetByID(r.Context(), session.OwnerID)
			if err != nil {
				InternalServerError(w, r, err)
				return
			}
			currentUserProps = ui.FromUser(user)
		}

		postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || postID <= 0 {
			ErrorHandler(w, r, ui.ErrorProps{
				Subtitle: "Malformed Page ID!",
				Code:     http.StatusBadRequest,
			})
			return
		}

		post, err := services.Post.GetByID(r.Context(), postID)
		if err != nil {
			if errors.Is(err, service.ErrPostNotFound) {
				ErrorHandler(w, r, ui.ErrorProps{
					Subtitle: "Post Not Found!",
					Code:     http.StatusNotFound,
				})
				return
			}
			InternalServerError(w, r, err)
			return
		}

		author, err := services.User.GetByID(r.Context(), post.AuthorID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		ui.SafeRender(w, ui.PostPage(currentUserProps, ui.FromPost(author, post)))
	}
}

func ViewNewPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := ShouldGetSession(w, r, services)
		if session == nil {
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		ui.SafeRender(w, ui.NewPostPage(ui.FromUser(user)))
	}
}

func ViewPostList(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := MaybeGetSession(w, r, services)
		if !ok {
			return
		}

		var currentUserProps ui.SessionProps
		if session != nil {
			user, err := services.User.GetByID(r.Context(), session.OwnerID)
			if err != nil {
				InternalServerError(w, r, err)
				return
			}
			currentUserProps = ui.FromUser(user)
		}

		var pageIdx int
		searchKeywords := r.URL.Query().Get("search")

		if r.PathValue("index") != "" {
			var err error
			pageIdx, err = strconv.Atoi(r.PathValue("index"))
			if err != nil || pageIdx < 0 {
				ErrorHandler(w, r, ui.ErrorProps{
					Subtitle: "Malformed Page Index!",
					Code:     http.StatusBadRequest,
				})
				return
			}
		}

		posts, err := services.Post.GetMany(r.Context(), &service.PostFilter{
			BoardID: "index",
			Limit:   10,
			Offset:  pageIdx * 10,
			Keyword: searchKeywords,
		})
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		arguments := make([]ui.PostProps, len(posts))

		for idx, post := range posts {
			author, err := services.User.GetByID(r.Context(), post.AuthorID)
			if err != nil {
				InternalServerError(w, r, err)
				return
			}

			arguments[idx] = ui.FromPost(author, post)
		}

		// TEMPOARY
		maxIndex, err := services.Post.PostCount(r.Context(), "index")
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		c := ui.PostList(currentUserProps, arguments, pageIdx, int(math.Ceil(float64(maxIndex)/10)))

		ui.SafeRender(w, c)
	}
}

func PostPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := ShouldGetSession(w, r, services)
		if session == nil {
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		content := r.FormValue("content")

		post, err := services.Post.NewPost(r.Context(), user, &service.CreatePostParams{
			Content: []byte(content),
			BoardID: "index",
		})
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		http.Redirect(w, r, yapp.RoutePost+"/"+strconv.FormatInt(post.ID, 10), http.StatusMovedPermanently)
	}
}
