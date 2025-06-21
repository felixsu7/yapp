package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"yapp"
)

type Session struct {
	Token   string
	OwnerID int64
	Issued  time.Time
	Expires time.Time
	Expired bool
}

type CreateSessionParams struct {
	Token   string
	Issued  time.Time
	Expiry  time.Time
	OwnerId int64
}

type SessionQuery struct {
	Token   string
	OwnerId int64
	Expired bool

	Limit  int
	Offset int

	Count bool
}

type SessionQueryResult struct {
	Sessions []*Session
	Count    int
}

func (r SessionQueryResult) One() *Session {
	if len(r.Sessions) == 0 {
		return nil
	}

	return r.Sessions[0]
}

type SessionDataLayer interface {
	Create(ctx context.Context, details *CreateSessionParams) (*Session, error)
	Query(ctx context.Context, query *SessionQuery) (*SessionQueryResult, error)
	Update(ctx context.Context, oldSession *Session, newSession *Session) (*Session, error)
}

type SessionService struct {
	dl     SessionDataLayer
	config *yapp.Config
}

func NewSessionService(dl SessionDataLayer, config *yapp.Config) *SessionService {
	return &SessionService{
		dl:     dl,
		config: config,
	}
}

func (ss *SessionService) Issue(ctx context.Context, user *User) (*Session, error) {
	if user.CurrentSession != "" {
		_, err := ss.dl.Query(ctx, &SessionQuery{Token: user.CurrentSession})
		if err != nil && !errors.Is(err, ErrSessionNotExist) {
			return nil, fmt.Errorf("determine if user has session: %w", err)
		}
		if err == nil {
			return nil, ErrSessionExist
		}
	}

	issuedAt := time.Now()
	expiresAt := issuedAt.Add(ss.config.Sessions.ExpirationDuration)
	token := newToken()

	session, err := ss.dl.Create(ctx, &CreateSessionParams{
		Token:   token,
		Issued:  issuedAt,
		Expiry:  expiresAt,
		OwnerId: user.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("IssueSession: %w", err)
	}

	return session, nil
}

func (ss *SessionService) GetByToken(ctx context.Context, token string) (*Session, error) {
	if token == "" {
		return nil, ErrNotLoggedIn
	}
	query, err := ss.dl.Query(ctx, &SessionQuery{Token: token})
	if err != nil && !errors.Is(err, ErrSessionNotExist) {
		return nil, fmt.Errorf("GetByToken: %w", err)
	}
	if errors.Is(err, ErrSessionNotExist) || query.Count == 0 {
		return nil, ErrSessionNotExist
	}

	session := query.One()

	if session.Expired {
		return nil, ErrSessionExpired
	}

	if err := ss.EnforceExpiry(ctx, session); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return nil, fmt.Errorf("session was already expired: %w", err)
		}
		return nil, fmt.Errorf("enforcing expiry on GetByToken: %w", err)
	}

	return session, nil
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
	newSession := &Session{
		Token:   session.Token,
		OwnerID: session.OwnerID,
		Issued:  session.Issued,
		Expires: session.Expires,
		Expired: true,
	}
	_, err := ss.dl.Update(ctx, session, newSession)
	if err != nil && !errors.Is(err, ErrSessionNotExist) {
		return fmt.Errorf("ExpireSession query: %w", err)
	}
	if errors.Is(err, ErrSessionNotExist) {
		return ErrSessionNotExist
	}

	session.Expired = true

	return nil
}

func (ss *SessionService) Close() error {
	return ErrNotImplemented
}
