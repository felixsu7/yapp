package storage

import (
	"context"
	"errors"
	"net/mail"
	"time"

	"golang.org/x/crypto/bcrypt"
	"yapp/ent"
	"yapp/ent/session"
	"yapp/ent/user"
)

var (
	ErrEmailRequired    = errors.New("email required")
	ErrEmailUsed        = errors.New("email is already used")
	ErrInvalidEmail     = errors.New("invaild email")
	ErrPasswordTooLong  = errors.New("password is too long")
	ErrPasswordTooShort = errors.New("password is too short")
	ErrUserExist        = errors.New("user already does exist")
	ErrUserNotExist     = errors.New("user does not exist")
	ErrUsernameTooLong  = errors.New("username too long")
	ErrUsernameTooShort = errors.New("username too short")
	ErrWrongPassword    = errors.New("wrong password")
)

// This will not make a new session.
func (s *Storage) RegisterUser(
	ctx context.Context,
	username, email, displayName string,
	plaintextPassword []byte,
) (*ent.User, error) {
	existingUsername, err := s.ORM.User.Query().Where(user.Username(username)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existingUsername {
		return nil, ErrUserExist
	}

	if email == "" && s.cfg.Emails.RequiredOnRegistration {
		return nil, ErrEmailRequired
	}

	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, ErrInvalidEmail
		}
	}

	if email != "" && !s.cfg.Emails.AllowMultipleUsersOnOneEmail {
		existingEmail, err := s.ORM.User.Query().Where(user.Email(email)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if existingEmail {
			return nil, ErrEmailUsed
		}
	}

	if len(username) < s.cfg.Usernames.MinLength {
		return nil, ErrUsernameTooShort
	}
	if len(username) > s.cfg.Usernames.MaxLength {
		return nil, ErrUsernameTooLong
	}

	if len(plaintextPassword) < s.cfg.Passwords.MinLength {
		return nil, ErrPasswordTooShort
	}
	if len(plaintextPassword) > s.cfg.Passwords.MaxLength {
		return nil, ErrPasswordTooLong
	}

	userCreator := s.ORM.User.Create().
		SetUsername(username).
		SetEmail(email).
		SetDisplayName(displayName)

	passwordHash, err := bcrypt.GenerateFromPassword(plaintextPassword, bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	userCreator.SetPasswordHash(passwordHash)

	return userCreator.Save(ctx)
}

// LoginUser simply returns the user if the provided username and password is correct.
// It does not do anything related to sessions.
// See [EnsureSession].
func (s *Storage) LoginUser(
	ctx context.Context,
	username string,
	plaintextPassword []byte,
) (*ent.User, error) {
	user, err := s.ORM.User.Query().Where(user.Username(username)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrUserNotExist
		}

		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(user.PasswordHash, plaintextPassword)
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrWrongPassword
		}

		return nil, err
	}

	return user, nil
}

// UserBySession gets a User by a token
// It will not return a User if the session associated with token was already expired
// and the said session will be revoked as well.
func (s *Storage) UserBySession(ctx context.Context, token string) (*ent.User, error) {
	session, err := s.ORM.Session.Query().Where(session.Token(token)).WithUser().Only(ctx)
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

	return session.Edges.UserOrErr()
}
