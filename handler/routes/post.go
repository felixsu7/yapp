package routes

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"yapp/handler/ui"
	"yapp/service"
)

var ErrMalformedPageIndex = errors.New("malformed page index")

func ViewPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
		if err != nil && !errors.Is(err, service.ErrNotLoggedIn) {
			if errors.Is(err, service.ErrSessionNotExist) {
				UnsetSession(w)
				return
			}

			InternalServerError(w, r, err)
			return
		}

		var currentUserProps ui.SessionProps
		if err == nil {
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

		SafeRender(w, ui.PostPage(currentUserProps, ui.FromPost(author, post)))
	}
}

func ViewNewPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
		if err != nil {
			if errors.Is(err, service.ErrNotLoggedIn) {
				ErrorHandler(w, r, ui.ErrorProps{
					Subtitle: "You are not logged in!",
					Code:     http.StatusUnauthorized,
				})
				return
			}

			if errors.Is(err, service.ErrSessionNotExist) {
				UnsetSession(w)
				return
			}

			InternalServerError(w, r, err)
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		SafeRender(w, ui.NewPostPage(ui.FromUser(user)))
	}
}

func ViewPostList(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
		if err != nil && !errors.Is(err, service.ErrNotLoggedIn) {
			if errors.Is(err, service.ErrSessionNotExist) {
				UnsetSession(w)
				return
			}

			InternalServerError(w, r, err)
			return
		}

		var currentUserProps ui.SessionProps
		if err == nil {
			user, err := services.User.GetByID(r.Context(), session.OwnerID)
			if err != nil {
				InternalServerError(w, r, err)
				return
			}
			currentUserProps = ui.FromUser(user)
		}

		var pageIdx int

		if r.PathValue("index") != "" {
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

		SafeRender(w, c)
	}
}

func PostPost(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := services.Session.GetByToken(r.Context(), GetSessionToken(r))
		if err != nil {
			if errors.Is(err, service.ErrNotLoggedIn) {
				ErrorHandler(w, r, ui.ErrorProps{
					Subtitle: "You are not logged in!",
					Code:     http.StatusUnauthorized,
				})
				return
			}

			if errors.Is(err, service.ErrSessionNotExist) {
				UnsetSession(w)
				return
			}

			InternalServerError(w, r, err)
			return
		}

		user, err := services.User.GetByID(r.Context(), session.OwnerID)
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		content := r.FormValue("content")

		post, err := services.Post.Create(r.Context(), user, &service.NewPost{
			Content: []byte(content),
			BoardID: "index",
		})
		if err != nil {
			InternalServerError(w, r, err)
			return
		}

		http.Redirect(w, r, "/post/"+strconv.FormatInt(post.ID, 10), http.StatusMovedPermanently)
	}
}
