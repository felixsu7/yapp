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
	ErrFieldNotFilled   = errors.New("field not filled")
	ErrSessionInvalid   = errors.New("session invalid")
)

/*
RegisterUser is a wrapper function for registering an user, intended to be called directly with form values.
This does not create a new session for the new user.

Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
Returns ErrUserExist if there is already an user associated with the provided username.
Returns ErrEmailRequired if Config.Emails.RequiredOnRegistration is true and email is empty.
Returns ErrInvalidEmail if email is not empty but is invaild.
Returns ErrEmailUsed if Config.Emails.AllowMultipleUsersOnOneEmail is false and there is already an user associated with the provided email.
ErrUsernameTooShort, ErrUsernameTooLong, ErrPasswordTooShort, ErrPasswordTooLong, pretty self-explanatory.
*/
func (s *Storage) RegisterUser(
	ctx context.Context,
	username, email, displayName string,
	plaintextPassword []byte,
) (*ent.User, error) {
	if username == "" && len(plaintextPassword) == 0 {
		return nil, ErrFieldNotFilled
	}

	existingUsername, err := s.ORM.User.Query().Where(user.Username(username)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existingUsername {
		return nil, ErrUserExist
	}

	if email == "" && s.Config.Emails.RequiredOnRegistration {
		return nil, ErrEmailRequired
	}

	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, ErrInvalidEmail
		}
	}

	if email != "" && !s.Config.Emails.AllowMultipleUsersOnOneEmail {
		existingEmail, err := s.ORM.User.Query().Where(user.Email(email)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if existingEmail {
			return nil, ErrEmailUsed
		}
	}

	if len(username) < s.Config.Usernames.MinLength {
		return nil, ErrUsernameTooShort
	}
	if len(username) > s.Config.Usernames.MaxLength {
		return nil, ErrUsernameTooLong
	}

	if len(plaintextPassword) < s.Config.Passwords.MinLength {
		return nil, ErrPasswordTooShort
	}
	if len(plaintextPassword) > s.Config.Passwords.MaxLength {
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

/*
LoginUser is wrapper function for checking if the provided credentials is correct, this does not create a new session for the user if it is successful, callers should be careful to not directly tell the client these errors, instead, present a generic error.

Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
Returns ErrUserNotExist if the username does not correspond to any registered user.
Returns ErrWrongPassword if the password is incorrect.
Anything else is unexpected and should be handled as an internal server error.
*/
func (s *Storage) LoginUser(
	ctx context.Context,
	username string,
	plaintextPassword []byte,
) (*ent.User, error) {
	if username == "" || len(plaintextPassword) == 0 {
		return nil, ErrFieldNotFilled
	}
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

/*
UserBySession gets the user associated with the provided session token.

Returns ErrSessionInvalid if token is empty.
Returns ErrSessionNotExist if there is no session associated with the token.
Returns ErrSessionExpired if the associated session has been expired.
Anything else is unexpected and should be handled as an internal server error.
*/
func (s *Storage) UserBySession(ctx context.Context, token string) (*ent.User, error) {
	if token == "" {
		return nil, ErrSessionInvalid
	}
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
