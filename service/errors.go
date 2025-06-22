package service

import (
	"errors"
	"regexp"
)

var usernameValidator = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

var (
	ErrNotImplemented = errors.New("not implemented")

	ErrInvalidQuery               = errors.New("invalid query")
	ErrExistingAndOldDataMismatch = errors.New("existing and old data mismatches")
	ErrCannotChangeDataId         = errors.New("cannot change data id")

	ErrEmailRequired = errors.New("email required")
	ErrEmailUsed     = errors.New("email is already used")

	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidUsername = errors.New("invalid username")

	ErrMalformedPostID    = errors.New("malformed post id")
	ErrInvalidLimitOffset = errors.New("invalid limit/offset")
	ErrPostNotFound       = errors.New("post not found")

	ErrSessionExist    = errors.New("session already does exist")
	ErrSessionNotExist = errors.New("session does not exist")
	ErrSessionInvalid  = errors.New("session invalid")

	ErrSessionExpired    = errors.New("session has been already expired")
	ErrSessionNotExpired = errors.New("session is not expired yet")

	ErrUserExist    = errors.New("user already does exist")
	ErrUserNotExist = errors.New("user does not exist")

	ErrBoardNotExist    = errors.New("board not exist")
	ErrBoardExist       = errors.New("board exists")
	ErrBoardIdNotFilled = errors.New("board id field not filled")

	ErrIncorrectCredentials = errors.New("incorrect credentials")
	ErrBadForm              = errors.New("bad form")

	ErrPasswordFieldNotFilled = errors.New("password field not filled")
	ErrPasswordTooLong        = errors.New("password too long")
	ErrPasswordTooShort       = errors.New("password is too short")

	ErrUsernameFieldNotFilled = errors.New("username field not filled")
	ErrUsernameTooLong        = errors.New("username too long")
	ErrUsernameTooShort       = errors.New("username too short")

	ErrNotLoggedIn = errors.New("not logged in")
)
