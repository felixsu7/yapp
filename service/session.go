package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"yapp"
	"yapp/service/datalayer/queries"
)

type Session struct {
	Token   string
	OwnerID int64
	Issued  time.Time
	Expires time.Time
}

func loadSession(rawSession queries.Session) Session {
	return Session{
		Token:   rawSession.Token,
		OwnerID: rawSession.OwnerID,
		Issued:  rawSession.IssuedAt,
		Expires: rawSession.ExpiresAt,
	}
}

type SessionService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *yapp.Config
	cache   map[string]*Session
}

func NewSessionService(db *sql.DB, config *yapp.Config) *SessionService {
	return &SessionService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[string]*Session),
	}
}

func (ss *SessionService) Issue(ctx context.Context, user *User) (*Session, error) {
	if user.CurrentSession != "" {
		_, err := ss.queries.GetSessionByToken(ctx, user.CurrentSession)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("determine if user has session: %w", err)
		}
		if err == nil {
			return nil, ErrSessionExist
		}
	}

	issuedAt := time.Now()
	expiresAt := issuedAt.Add(ss.config.Sessions.ExpirationDuration)
	token := newToken()
	identifiers := make([]byte, 0)

	rawSession, err := ss.queries.IssueSession(ctx, queries.IssueSessionParams{
		Token:       token,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		OwnerID:     user.ID,
		Identifiers: identifiers,
	})
	if err != nil {
		return nil, fmt.Errorf("IssueSession: %w", err)
	}

	session := loadSession(rawSession)

	return &session, nil
}

func (ss *SessionService) GetByToken(ctx context.Context, token string) (*Session, error) {
	if token == "" {
		return nil, ErrNotLoggedIn
	}
	rawSession, err := ss.queries.GetSessionByToken(ctx, token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetByToken: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotExist
	}

	if rawSession.Expired {
		return nil, ErrSessionExpired
	}

	session := loadSession(rawSession)
	if err := ss.EnforceExpiry(ctx, &session); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return nil, fmt.Errorf("session was already expired: %w", err)
		}
		return nil, fmt.Errorf("enforcing expiry on GetByToken: %w", err)
	}

	return &session, nil
}

func (ss *SessionService) EnforceExpiry(ctx context.Context, session *Session) error {
	if session.Expires.Before(time.Now()) {
		err := ss.Expire(ctx, session)
		if err != nil {
			return fmt.Errorf("enforcing expiry: %w", err)
		}
		return ErrSessionExpired
	}
	return nil
}

func (ss *SessionService) Expire(ctx context.Context, session *Session) error {
	err := ss.queries.ExpireSession(ctx, session.Token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("ExpireSession query: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSessionNotExist
	}

	return nil
}

func (ss *SessionService) Close() error {
	return ErrNotImplemented
}
