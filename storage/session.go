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

// NewSession associates a new session with user, will error if there is already a session associated with usee.
func (s *Storage) NewSession(ctx context.Context, user *ent.User) (*ent.Session, error) {
	existing, err := s.ORM.Session.Query().Where(session.OwnerID(user.ID)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existing {
		return nil, ErrSessionExist
	}

	createdAt := time.Now()
	expiresAt := createdAt.Add(s.cfg.Sessions.ExpirationDuration)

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

// EnsureSession ensures that the user has a non-expired session unless there is unexpected error.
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

// Will not return a session if it is expired, and said session will be revoked as well.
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

// Will not return a session if it is expired, and said session will be revoked as well.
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

// RevokeSession revokes session, will error if the session isn't expired yet, unless force is set to true.
// TODO instead of deleting it, mark it as revoked instead.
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
