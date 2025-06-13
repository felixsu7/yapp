package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"yapp/models"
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
func (s *Store) NewSession(ctx context.Context, user *models.User) (*models.Session, error) {
	exists, err := models.SessionExists(ctx, s, user.CurrentSession.V)
	if err != nil {
		return nil, err
	}
	if exists {
		// existing, err := models.SessionExists(ctx, s, user.CurrentSession.V)
		// if err != nil {
		// 	return nil, err
		// }
		// if existing {
		return nil, ErrSessionExist
		// }
	}

	issuedAt := time.Now()
	expiresAt := issuedAt.Add(s.Config.Sessions.ExpirationDuration)
	token := newToken()
	identifiers := make([]byte, 0)

	session, err := models.Sessions.Insert(&models.SessionSetter{
		Token:       &token,
		OwnerID:     &user.ID,
		IssuedAt:    &issuedAt,
		ExpiresAt:   &expiresAt,
		Identifiers: &identifiers,
	}).One(ctx, s)
	if err != nil {
		return nil, err
	}

	if err := user.Update(ctx, s, &models.UserSetter{
		CurrentSession: &sql.Null[string]{V: session.Token, Valid: true},
	}); err != nil {
		return nil, err
	}

	return session, nil
}

/*
EnsureSession will ensure to return a session for user unless there is an unexpected error.
*/
func (s *Store) EnsureSession(ctx context.Context, user *models.User) (*models.Session, error) {
	session, err := models.FindSession(ctx, s, user.CurrentSession.V)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return s.NewSession(ctx, user)
		}

		return nil, err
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
func (s *Store) SessionByToken(ctx context.Context, token string) (*models.Session, error) {
	session, err := models.FindSession(ctx, s, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotExist
		}

		return nil, err
	}

	return session, nil
}

/*
SessionByUser returns the session associated with user, unless it has been expired; does not handle invalid users.

Returns ErrSessionNotExist if there is no session associated with token.
Returns ErrSessionExpired if the associated session has been expired.
*/
//
// func (s *Store) SessionByUser(ctx context.Context, user int32) (*models.Session, error) {
// 	session, err := models.Sessions.Query(models.SelectWhere.Sessions.OwnerID.EQ(user)).One(ctx, s)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, ErrSessionNotExist
// 		}
//
// 		return nil, err
// 	}
//
// 	return session, nil
// }

/*
RevokeSession only revokes session if hasn't expired yet, but if force is true, revoke it anyways.

Returns ErrSessionNotExpired if force is false and session hasn't expired yet.
*/
func (s *Store) RevokeSession(ctx context.Context, session *models.Session, force bool) error {
	if !force && session.ExpiresAt.After(time.Now()) {
		return ErrSessionNotExpired
	}

	if err := session.LoadOwnerUser(ctx, s); err != nil {
		return err
	}

	err := session.Delete(ctx, s)
	if err != nil {
		return err
	}

	err = session.R.OwnerUser.Update(ctx, s, &models.UserSetter{
		CurrentSession: &sql.Null[string]{Valid: true},
	})
	if err != nil {
		return err
	}

	return nil
}
