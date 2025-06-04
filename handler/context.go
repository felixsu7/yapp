package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"yapp/ent"
	"yapp/storage"
)

const SessionTokenCookie = "session_token"

var (
	ErrNotLoggedIn          = errors.New("not logged in")
	ErrSessionNotLoaded     = errors.New("session not loaded")
	ErrSessionOwnerMismatch = errors.New("session owner mismatch")
	ErrShouldReauth         = errors.New("should reauth")
)

// Context holds structs that are associated with the current request, as well as wrapper functions for database operations.
// Implements the context.Context interface by forwarding the calls to the inner http.Request.Context().
// If W and R is nil, the context is not in the scope of a request.
type Context struct {
	S   *storage.Storage
	Log *slog.Logger

	W http.ResponseWriter
	R *http.Request

	session *ent.Session
	user    *ent.User
}

// NewContext returns a new Context with only persistent structs, use Context.Populate() for request-scoped contexts.
func NewContext(s *storage.Storage, l *slog.Logger) *Context {
	return &Context{
		S:   s,
		Log: l,
	}
}

// Returns a request-scoped copy of Context, handlers does not need to do this as CustomHandler.ServeHTTP already does it.
func (ctx *Context) Populate(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		W:   w,
		R:   r,
		S:   ctx.S,
		Log: ctx.Log,
	}
}

/*
LoadSession loads the session associated with the session_token cookie into the Context.

Returns ErrNotLoggedIn if there is no session token in the request.
Returns ErrShouldReauth if there is a session token in the request, but it can not be used; wraps ErrSessionNotExist or ErrSessionExpired.
*/
func (ctx *Context) LoadSession() (*ent.Session, error) {
	cookie, err := ctx.R.Cookie(SessionTokenCookie)
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return nil, err
	}

	if errors.Is(err, http.ErrNoCookie) {
		return nil, ErrNotLoggedIn
	}

	session, err := ctx.S.SessionByToken(ctx, cookie.Value)
	if err != nil {
		if errors.Is(err, storage.ErrSessionNotExist) || errors.Is(err, storage.ErrSessionExpired) {
			return nil, errors.Join(ErrShouldReauth, err)
		}

		return nil, err
	}
	ctx.session = session

	return ctx.session, nil
}

// SetSession sets the session into the Request/Client, callers need to be careful as this does not handle invalid or expired sessions.
func (ctx *Context) SetSession(session *ent.Session) {
	cookie := &http.Cookie{
		Name:    SessionTokenCookie,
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

// Same as SetSession, but also sets the user to avoid excessive database operations.
// Throws ErrSessionOwnerMismatch if the session owner and user does not match.
func (ctx *Context) SetSessionAndUser(session *ent.Session, user *ent.User) error {
	if session.OwnerID != user.ID {
		return ErrSessionOwnerMismatch
	}

	cookie := &http.Cookie{
		Name:    SessionTokenCookie,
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
// Throws ErrSessionNotLoaded if there is no session loaded in the Context.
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
