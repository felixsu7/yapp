package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"time"
	"yapp"
	"yapp/service/datalayer/queries"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID             int64
	Username       string
	EmailAddress   string
	PasswordHash   []byte
	DisplayName    string
	RegisteredAt   time.Time
	CurrentSession string
}

func loadUser(rawUser queries.User) User {
	var currentSession string
	switch rawUser.CurrentSession.(type) {
	case string:
		currentSession = rawUser.CurrentSession.(string)
	case nil:
		currentSession = ""
	default:
		panic("schema error: users.current_session is not either a string or nil.")
	}

	return User{
		ID:             rawUser.ID,
		Username:       rawUser.Username,
		EmailAddress:   rawUser.Email,
		PasswordHash:   rawUser.PasswordHash,
		DisplayName:    rawUser.DisplayName,
		RegisteredAt:   rawUser.CreatedAt,
		CurrentSession: currentSession,
	}
}

type UserService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *yapp.Config

	cache           map[int64]*User
	usernameMapping map[string]int64
}

func NewUserService(db *sql.DB, config *yapp.Config) *UserService {
	return &UserService{
		queries: queries.New(db),
		db:      db,
		config:  config,

		cache:           make(map[int64]*User),
		usernameMapping: make(map[string]int64),
	}
}

type CreateUserParams struct {
	Username          string
	EmailAddress      string
	PlaintextPassword string
	DisplayName       string
}

func (details CreateUserParams) Validate(config *yapp.Config) error {
	errs := make([]error, 0)
	if details.Username == "" {
		errs = append(errs, ErrUsernameFieldNotFilled)
	}

	if details.PlaintextPassword == "" {
		errs = append(errs, ErrPasswordFieldNotFilled)
	}

	if !usernameValidator.MatchString(details.Username) {
		errs = append(errs, ErrInvalidUsername)
	}

	if details.EmailAddress == "" && config.Emails.RequiredOnRegistration {
		errs = append(errs, ErrEmailRequired)
	}

	if details.EmailAddress != "" {
		if _, err := mail.ParseAddress(details.EmailAddress); err != nil {
			errs = append(errs, ErrInvalidEmail)
		}
	}

	if len(details.Username) < config.Usernames.MinLength {
		errs = append(errs, ErrUsernameTooShort)
	}
	if len(details.Username) > config.Usernames.MaxLength {
		errs = append(errs, ErrUsernameTooLong)
	}

	if len(details.PlaintextPassword) < config.Passwords.MinLength {
		errs = append(errs, ErrPasswordTooShort)
	}
	if len(details.PlaintextPassword) > config.Passwords.MaxLength {
		errs = append(errs, ErrPasswordTooLong)
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return errors.Join(errs...)
	}

	return nil
}

func (us *UserService) CheckUsed(ctx context.Context, details *CreateUserParams) error {
	errs := make([]error, 0)

	_, err := us.GetByUsername(ctx, details.Username)
	if err != nil && !errors.Is(err, ErrUserNotExist) {
		return fmt.Errorf("determine if user exists: %w", err)
	}
	if err == nil {
		errs = append(errs, ErrUserExist)
	}

	if details.EmailAddress != "" && !us.config.Emails.AllowMultipleUsersOnOneEmail {
		existingEmails, err := us.queries.GetUsersByEmail(ctx, details.EmailAddress)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("determine if email is used: %w", err)
		}
		if len(existingEmails) != 0 {
			errs = append(errs, ErrEmailUsed)
		}
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return errors.Join(errs...)
	}

	return nil
}

func (us *UserService) Create(ctx context.Context, details *CreateUserParams) (*User, error) {
	if err := details.Validate(us.config); err != nil {
		return nil, err
	}

	if err := us.CheckUsed(ctx, details); err != nil {
		return nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(details.PlaintextPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("GenerateFromPassword: %w", err)
	}

	rawUser, err := us.queries.CreateUser(ctx, queries.CreateUserParams{
		Username:     details.Username,
		Email:        details.EmailAddress,
		PasswordHash: passwordHash,
		DisplayName:  details.DisplayName,
		CreatedAt:    time.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %w", err)
	}

	user := loadUser(rawUser)
	return &user, nil
}

func (us *UserService) GetByID(ctx context.Context, id int64) (*User, error) {
	rawUser, err := us.queries.GetUserByID(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetUserByID: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotExist
	}

	user := loadUser(rawUser)
	return &user, nil
}

func (us *UserService) GetByUsername(ctx context.Context, username string) (*User, error) {
	rawUser, err := us.queries.GetUserByUsername(ctx, username)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetUserByUsername: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotExist
	}

	user := loadUser(rawUser)
	return &user, nil
}

func (us *UserService) Update(ctx context.Context, user *User) (*User, error) {
	return nil, ErrNotImplemented
}

func (us *UserService) SetSession(ctx context.Context, user *User, session *Session) error {
	var token string
	if session != nil {
		token = session.Token
	}

	_, err := us.queries.UpdateUserSession(ctx, queries.UpdateUserSessionParams{
		CurrentSession: token,
		ID:             user.ID,
	})
	if err != nil {
		return fmt.Errorf("set user session to new session: %w", err)
	}

	user.CurrentSession = token

	return nil
}

type UserLoginForm struct {
	Username          string
	PlaintextPassword string
}

func (details UserLoginForm) Validate() error {
	errs := make([]error, 0)
	if details.Username == "" {
		errs = append(errs, ErrUsernameFieldNotFilled)
	}

	if details.PlaintextPassword == "" {
		errs = append(errs, ErrPasswordFieldNotFilled)
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return errors.Join(errs...)
	}

	return nil
}

func (us *UserService) Authenticate(ctx context.Context, details *UserLoginForm) (*User, error) {
	if err := details.Validate(); err != nil {
		return nil, err
	}

	rawUser, err := us.queries.GetUserByUsername(ctx, details.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.Join(ErrBadForm, ErrIncorrectCredentials)
		}

		return nil, fmt.Errorf("authenticate user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(rawUser.PasswordHash, []byte(details.PlaintextPassword)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, errors.Join(ErrBadForm, ErrIncorrectCredentials)
		}
		return nil, fmt.Errorf("CompareHashAndPassword: %w", err)
	}

	user := loadUser(rawUser)
	return &user, nil
}

func (us *UserService) Close() error {
	return ErrNotImplemented
}
