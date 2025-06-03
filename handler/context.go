package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"yapp/ent"
	"yapp/storage"
)

var (
	ErrNotLoggedIn          = errors.New("not logged in")
	ErrSessionNotLoaded     = errors.New("session not loaded")
	ErrSessionOwnerMismatch = errors.New("session owner mismatch")
	ErrShouldReauth         = errors.New("should reauth")
)

// Context acts as a container of many structs that are used by the handlers.
// Thus cutting down on long function signatures and providing helper methods in a cleaner way.

// If W and R is nil, the context is not in the scope of a request.
// It is not like context.Context though, maybe rename it to avoid confusion?
type Context struct {
	S   *storage.Storage
	Log *slog.Logger

	W http.ResponseWriter
	R *http.Request

	session *ent.Session
	user    *ent.User
}

// Returns a new Context holding structs that does not change per request; Use Context.Populate for handlers.
func NewContext(
	s *storage.Storage,
	l *slog.Logger,
) *Context {
	return &Context{
		S:   s,
		Log: l,
	}
}

// Returns a request-scoped copy of Context.
// Handlers does not need to do this as CustomHandler.ServeHTTP already does it.
func (ctx *Context) Populate(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		W:   w,
		R:   r,
		S:   ctx.S,
		Log: ctx.Log,
	}
}

// LoadSession loads the session associated with the session_token cookie in the request.
// The session may be expired or invalid, or the associated cookie is empty, in that case, this will return an error.
func (ctx *Context) LoadSession() error {
	cookie, err := ctx.R.Cookie("session_token")
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return err
	}

	if errors.Is(err, http.ErrNoCookie) {
		return ErrNotLoggedIn
	}

	session, err := ctx.S.SessionByToken(ctx, cookie.Value)
	if err != nil {
		if errors.Is(err, storage.ErrSessionNotExist) || errors.Is(err, storage.ErrSessionExpired) {
			// Let's just assume that if the session doesn't exist, is just the session expired a long time ago
			// If it doesn't exist in the first place, it's still better to consider it as needing to reauth.
			return ErrShouldReauth
		}

		return err
	}
	ctx.session = session

	return nil
}

// SetSession sets the session of the request and this context, and sets ctx.User to nil.
// This does not handle invalid or expired sessions.
func (ctx *Context) SetSession(session *ent.Session) {
	cookie := &http.Cookie{
		Name:    "session_token",
		Value:   session.Token,
		Expires: session.ExpiresAt,
		Path:    "/",

		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(ctx.W, cookie)

	ctx.session = session
	ctx.user = nil
}

// Same as SetSession, but also sets the user to avoid excessive querying.
// Throws ErrSessionOwnerMismatch if the session owner and user does not match.
func (ctx *Context) SetSessionAndUser(session *ent.Session, user *ent.User) error {
	if session.OwnerID != user.ID {
		return ErrSessionOwnerMismatch
	}

	cookie := &http.Cookie{
		Name:    "session_token",
		Value:   session.Token,
		Expires: session.ExpiresAt,
		Path:    "/",

		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(ctx.W, cookie)

	ctx.session = session
	ctx.user = user

	return nil
}

// User returns the user associated with the session.
// This handles the event of when session's owner and the current user mismatch.
// Throws ErrSessionNotLoaded if there is no session loaded.
func (ctx *Context) User() (*ent.User, error) {
	if ctx.session == nil {
		return nil, ErrSessionNotLoaded
	}

	user, err := ctx.S.UserBySession(ctx, ctx.session.Token)
	if err != nil {
		return nil, err
	}

	if ctx.user == nil || ctx.session.OwnerID != user.ID {
		ctx.user = user
	}

	return ctx.user, nil
}

// Deadline calls the http.Request.Context().Deadline.
func (ctx *Context) Deadline() (time.Time, bool) {
	return ctx.R.Context().Deadline()
}

// Done calls the http.Request.Context().Done.
func (ctx *Context) Done() <-chan struct{} {
	return ctx.R.Context().Done()
}

// Err calls the http.Request.Context().Err.
func (ctx *Context) Err() error {
	return ctx.R.Context().Err()
}

// Value calls the http.Request.Context().Value.
func (ctx *Context) Value(key any) any { //nolint:ireturn
	return ctx.R.Context().Value(key)
}
