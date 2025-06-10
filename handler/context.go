package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"
	"yapp/models"
	"yapp/store"

	"github.com/google/uuid"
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
	Store *store.Store

	W http.ResponseWriter
	R *http.Request

	RequestID uuid.UUID
	session   *models.Session
	user      *models.User
}

// NewContext returns a new Context with only persistent structs, use Context.Populate() for request-scoped contexts.
func NewContext(s *store.Store) *Context {
	return &Context{
		Store: s,
	}
}

// Returns a request-scoped copy of Context, handlers does not need to do this as CustomHandler.ServeHTTP already does it.
func (ctx *Context) Populate(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		W:         w,
		R:         r,
		Store:     ctx.Store,
		RequestID: uuid.Must(uuid.NewV7()),
	}
}

// Cookie returns the value of the cookie with the name, returns empty string if there is no associated cookie.
func (ctx *Context) Cookie(name string) string {
	cookie, err := ctx.R.Cookie(name)
	if errors.Is(err, http.ErrNoCookie) {
		return ""
	}

	return cookie.Value
}

// SetCookie sets the cookie into the request, it doesn't check if there is already existing cookie with that name.
func (ctx *Context) SetCookie(name, value string, expires time.Time) {
	cookie := &http.Cookie{
		Name:    name,
		Value:   value,
		Expires: expires,

		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(ctx.W, cookie)
}

// Shorthand for Context.SetCookie(name, "", time.UnixMilli(0)), or deleting the cookie.
func (ctx *Context) DeleteCookie(name string) {
	ctx.SetCookie(name, "", time.UnixMilli(0))
}

// LoggedIn checks if the client is logged in and has a session that hasn't expired yet.
// Call Context.LoadSession first; though the SessionLoader already does this.
func (ctx *Context) LoggedIn() bool {
	if ctx.session == nil {
		return false
	}
	if ctx.session.ExpiresAt.Before(time.Now()) { // Expired
		err := ctx.Store.RevokeSession(ctx, ctx.session, false)
		if err != nil {
			slog.ErrorContext(ctx, err.Error())
		}

		return false
	}

	return true
}

// Session returns the current loaded session or nil if it isn't loaded or it is expired.
func (ctx *Context) Session() *models.Session {
	if ctx.session == nil {
		return nil
	}
	if ctx.session.ExpiresAt.Before(time.Now()) {
		err := ctx.Store.RevokeSession(ctx, ctx.session, false)
		if err != nil {
			slog.ErrorContext(ctx, err.Error())
		}

		return nil
	}

	return ctx.session
}

/*
LoadSession loads the session associated with the session_token cookie into the Context.

Returns ErrNotLoggedIn if there is no session token in the request.
Returns ErrShouldReauth if there is a session token in the request, but it can not be used; wraps ErrSessionNotExist or ErrSessionExpired.
*/
func (ctx *Context) LoadSession() (*models.Session, error) {
	sessionToken := ctx.Cookie(SessionTokenCookie)
	if sessionToken == "" {
		return nil, ErrNotLoggedIn
	}

	session, err := ctx.Store.SessionByToken(ctx, sessionToken)
	if err != nil {
		if errors.Is(err, store.ErrSessionNotExist) || errors.Is(err, store.ErrSessionExpired) {
			return nil, errors.Join(ErrShouldReauth, err)
		}

		return nil, err
	}
	ctx.session = session

	return ctx.session, nil
}

// SetSession sets the session into the Request/Client, callers need to be careful as this does not check for invalid or expired sessions.
func (ctx *Context) SetSession(session *models.Session) {
	ctx.SetCookie(SessionTokenCookie, session.Token, session.ExpiresAt)
	ctx.session = session
	ctx.user = nil
}

// Same as SetSession, but also sets the user to avoid excessive database operations.
// Throws ErrSessionOwnerMismatch if the session owner and user does not match.
func (ctx *Context) SetSessionAndUser(session *models.Session, user *models.User) error {
	if session.OwnerID != user.ID {
		return ErrSessionOwnerMismatch
	}

	ctx.SetCookie(SessionTokenCookie, session.Token, session.ExpiresAt)
	ctx.session = session
	ctx.user = user

	return nil
}

// User returns the user associated with the session.
// Throws ErrSessionNotLoaded if there is no session loaded in the Context.
func (ctx *Context) User() (*models.User, error) {
	if ctx.session == nil {
		return nil, ErrSessionNotLoaded
	}

	user, err := ctx.Store.UserBySession(ctx, ctx.session.Token)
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
