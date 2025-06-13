package store

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"regexp"
	"time"

	"yapp/models"

	"golang.org/x/crypto/bcrypt"
)

var usernameValidator = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

var (
	ErrEmailRequired    = errors.New("email required")
	ErrEmailUsed        = errors.New("email is already used")
	ErrInvalidEmail     = errors.New("invalid email")
	ErrPasswordTooLong  = errors.New("password is too long")
	ErrPasswordTooShort = errors.New("password is too short")
	ErrUserExist        = errors.New("user already does exist")
	ErrUserNotExist     = errors.New("user does not exist")
	ErrUsernameTooLong  = errors.New("username too long")
	ErrUsernameTooShort = errors.New("username too short")
	ErrWrongPassword    = errors.New("wrong password")
	ErrFieldNotFilled   = errors.New("field not filled")
	ErrSessionInvalid   = errors.New("session invalid")
	ErrInvalidUsername  = errors.New("invalid username")
)

/*
RegisterUser is a wrapper function for registering an user, intended to be called directly with form values.
This does not create a new session for the new user.

Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
Returns ErrUserExist if there is already an user associated with the provided username.
Returns ErrEmailRequired if Config.Emails.RequiredOnRegistration is true and email is empty.
Returns ErrInvalidEmail if email is not empty but is invalid.
Returns ErrEmailUsed if Config.Emails.AllowMultipleUsersOnOneEmail is false and there is already an user associated with the provided email.
ErrUsernameTooShort, ErrUsernameTooLong, ErrPasswordTooShort, ErrPasswordTooLong, pretty self-explanatory.
*/

type UserForm struct {
	Username          string
	Email             string
	PlaintextPassword string
	DisplayName       string
}

func (s *Store) RegisterUser(
	ctx context.Context, form UserForm,
) (*models.User, error) {
	if form.Username == "" && len(form.PlaintextPassword) == 0 {
		return nil, ErrFieldNotFilled
	}

	if !usernameValidator.MatchString(form.Username) {
		return nil, ErrInvalidUsername
	}

	if form.Email == "" && s.Config.Emails.RequiredOnRegistration {
		return nil, ErrEmailRequired
	}

	if form.Email != "" {
		if _, err := mail.ParseAddress(form.Email); err != nil {
			return nil, ErrInvalidEmail
		}
	}

	if len(form.Username) < s.Config.Usernames.MinLength {
		return nil, ErrUsernameTooShort
	}
	if len(form.Username) > s.Config.Usernames.MaxLength {
		return nil, ErrUsernameTooLong
	}

	if len(form.PlaintextPassword) < s.Config.Passwords.MinLength {
		return nil, ErrPasswordTooShort
	}
	if len(form.PlaintextPassword) > s.Config.Passwords.MaxLength {
		return nil, ErrPasswordTooLong
	}

	existingUsername, err := models.Users.Query(models.SelectWhere.Users.Username.EQ(form.Username)).Exists(ctx, s)
	if err != nil {
		return nil, err
	}
	if existingUsername {
		return nil, ErrUserExist
	}

	if form.Email != "" && !s.Config.Emails.AllowMultipleUsersOnOneEmail {
		existingEmail, err := models.Users.Query(models.SelectWhere.Users.Email.EQ(form.Email)).Exists(ctx, s)
		if err != nil {
			return nil, err
		}
		if existingEmail {
			return nil, ErrEmailUsed
		}
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(form.PlaintextPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user, err := models.Users.Insert(&models.UserSetter{
		Username:     &form.Username,
		Email:        &sql.Null[string]{V: form.Email, Valid: true},
		PasswordHash: &passwordHash,
		DisplayName:  &sql.Null[string]{V: form.DisplayName, Valid: true},
		CreatedAt:    &now,
		LastSeen:     &now,
	}).One(ctx, s)

	return user, err
}

/*
LoginUser is wrapper function for checking if the provided credentials is correct, this does not create a new session for the user if it is successful, callers should be careful to not directly tell the client these errors, instead, present a generic error.

Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
Returns ErrUserNotExist if the username does not correspond to any registered user.
Returns ErrWrongPassword if the password is incorrect.
*/
func (s *Store) LoginUser(
	ctx context.Context, form UserForm,
) (*models.User, error) {
	if form.Username == "" || len(form.PlaintextPassword) == 0 {
		return nil, ErrFieldNotFilled
	}
	user, err := models.Users.Query(models.SelectWhere.Users.Username.EQ(form.Username)).One(ctx, s)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotExist
		}

		return nil, err
	}
	err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(form.PlaintextPassword))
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
*/
// func (s *Store) UserBySession(ctx context.Context, token string) (*models.User, error) {
// 	if token == "" {
// 		return nil, ErrSessionInvalid
// 	}
//
// 	user, err := models.Users.Query(models.SelectWhere.Users.CurrentSession.EQ(token)).One(ctx, s)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, ErrSessionNotExist
// 		}
//
// 		return nil, err
// 	}
//
// 	return user, nil
// }
