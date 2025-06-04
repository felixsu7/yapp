package storage

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"yapp/ent"
	"yapp/ent/session"
)

var (
	ErrSessionExist      = errors.New("session already does exist")
	ErrSessionExpired    = errors.New("session has been already expired")
	ErrSessionNotExist   = errors.New("session does not exist")
	ErrSessionNotExpired = errors.New("session is not expired yet")
)

/*
NewSession creates a new session associated with user.

Returns ErrSessionExist if the user already has a session.
*/
func (s *Storage) NewSession(ctx context.Context, user *ent.User) (*ent.Session, error) {
	existing, err := s.ORM.Session.Query().Where(session.OwnerID(user.ID)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existing {
		return nil, ErrSessionExist
	}

	createdAt := time.Now()
	expiresAt := createdAt.Add(s.Config.Sessions.ExpirationDuration)

	session, err := s.ORM.Session.Create().
		SetUser(user).
		SetOwnerID(user.ID).
		SetCreatedAt(createdAt).
		SetExpiresAt(expiresAt).
		SetToken(newToken()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return session, nil
}

/*
EnsureSession will ensure to return a session for user unless there is an unexpected error.
*/
func (s *Storage) EnsureSession(ctx context.Context, user *ent.User) (*ent.Session, error) {
	session, err := s.SessionByUser(ctx, user.ID)
	if err != nil {
		if !errors.Is(err, ErrSessionNotExist) {
			return nil, err
		}

		return s.NewSession(ctx, user)
	}

	if session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, session, false)
		if err != nil {
			return nil, err
		}

		return s.NewSession(ctx, user)
	}

	return session, nil
}

/*
SessionByToken returns the session associated with token, unless it has been expired.

Returns ErrSessionNotExist if there is no session associated with token.
Returns ErrSessionExpired if the associated session has been expired.
*/
func (s *Storage) SessionByToken(ctx context.Context, token string) (*ent.Session, error) {
	session, err := s.ORM.Session.Query().Where(session.Token(token)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrSessionNotExist
		}

		return nil, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, session, false)
		if err != nil {
			return nil, err
		}

		return nil, ErrSessionExpired
	}

	return session, nil
}

/*
SessionByUser returns the session associated with user, unless it has been expired; does not handle invalid users.

Returns ErrSessionNotExist if there is no session associated with token.
Returns ErrSessionExpired if the associated session has been expired.
*/

func (s *Storage) SessionByUser(ctx context.Context, user uuid.UUID) (*ent.Session, error) {
	session, err := s.ORM.Session.Query().Where(session.OwnerID(user)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrSessionNotExist
		}

		return nil, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, session, false)
		if err != nil {
			return nil, err
		}

		return nil, ErrSessionExpired
	}

	return session, nil
}

/*
RevokeSession only revokes session if hasn't expired yet, but if force is true, revoke it anyways.

Returns ErrSessionNotExpired if force is false and session hasn't expired yet.
*/
func (s *Storage) RevokeSession(ctx context.Context, session *ent.Session, force bool) error {
	if !force && session.ExpiresAt.After(time.Now()) {
		return ErrSessionNotExpired
	}

	err := s.ORM.Session.DeleteOne(session).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}
