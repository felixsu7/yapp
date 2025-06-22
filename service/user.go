package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"time"

	"yapp"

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

type CreateUserParams struct {
	Username     string
	EmailAddress string
	PasswordHash []byte
	DisplayName  string
}

type UserRegisterForm struct {
	Username          string
	EmailAddress      string
	PlaintextPassword string
	DisplayName       string
}

func (details UserRegisterForm) Validate(config *yapp.Config) error {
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

type UserQuery struct {
	UserId   int64
	Username string
	Email    string

	Limit  int
	Offset int

	SearchName string

	RegisteredBefore time.Time
	RegisteredAfter  time.Time

	Count bool
}

type UserQueryResult struct {
	Users []*User
	Count int
}

func (r UserQueryResult) One() *User {
	if len(r.Users) == 0 {
		return nil
	}

	return r.Users[0]
}

type UserDataLayer interface {
	Create(ctx context.Context, details *CreateUserParams) (*User, error)
	Query(ctx context.Context, query *UserQuery) (*UserQueryResult, error)
	Update(ctx context.Context, oldUser *User, newUser *User) (*User, error)
}

type UserService struct {
	dl     UserDataLayer
	config *yapp.Config
}

func NewUserService(dl UserDataLayer, config *yapp.Config) *UserService {
	return &UserService{
		dl:     dl,
		config: config,
	}
}

func (us *UserService) checkUsed(ctx context.Context, details *UserRegisterForm) error {
	errs := make([]error, 0)

	_, err := us.GetByUsername(ctx, details.Username)
	if err != nil && !errors.Is(err, ErrUserNotExist) {
		return fmt.Errorf("determine if user exists: %w", err)
	}
	if err == nil {
		errs = append(errs, ErrUserExist)
	}

	if details.EmailAddress != "" && !us.config.Emails.AllowMultipleUsersOnOneEmail {
		existingEmails, err := us.dl.Query(ctx, &UserQuery{
			Email: details.EmailAddress,
			Limit: 1,
			Count: true,
		})
		if err != nil {
			return fmt.Errorf("determine if email is used: %w", err)
		}
		if existingEmails.Count != 0 {
			errs = append(errs, ErrEmailUsed)
		}
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return errors.Join(errs...)
	}

	return nil
}

func (us *UserService) Create(ctx context.Context, details *UserRegisterForm) (*User, error) {
	if err := details.Validate(us.config); err != nil {
		return nil, err
	}

	if err := us.checkUsed(ctx, details); err != nil {
		return nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(details.PlaintextPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("GenerateFromPassword: %w", err)
	}

	user, err := us.dl.Create(ctx, &CreateUserParams{
		Username:     details.Username,
		EmailAddress: details.EmailAddress,
		PasswordHash: passwordHash,
		DisplayName:  details.DisplayName,
	})
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %w", err)
	}

	return user, nil
}

func (us *UserService) GetByID(ctx context.Context, id int64) (*User, error) {
	query, err := us.dl.Query(ctx, &UserQuery{UserId: id})
	if err != nil && !errors.Is(err, ErrUserNotExist) {
		return nil, fmt.Errorf("GetUserByID: %w", err)
	}
	if errors.Is(err, ErrUserNotExist) {
		return nil, ErrUserNotExist
	}

	user := query.One()

	return user, nil
}

func (us *UserService) GetByUsername(ctx context.Context, username string) (*User, error) {
	query, err := us.dl.Query(ctx, &UserQuery{Username: username})
	if err != nil {
		return nil, fmt.Errorf("GetUserByUsername: %w", err)
	}
	if query.Count == 0 {
		return nil, ErrUserNotExist
	}

	user := query.One()
	return user, nil
}

func (us *UserService) Update(ctx context.Context, user *User) (*User, error) {
	return nil, ErrNotImplemented
}

func (us *UserService) SetSession(ctx context.Context, user *User, session *Session) error {
	var token string
	if session != nil {
		token = session.Token
	}

	newUser := &User{
		ID:             user.ID,
		Username:       user.Username,
		EmailAddress:   user.EmailAddress,
		PasswordHash:   user.PasswordHash,
		DisplayName:    user.DisplayName,
		RegisteredAt:   user.RegisteredAt,
		CurrentSession: token,
	}

	_, err := us.dl.Update(ctx, user, newUser)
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

	user, err := us.GetByUsername(ctx, details.Username)
	if err != nil && !errors.Is(err, ErrUserNotExist) {
		return nil, fmt.Errorf("authenticate user: %w", err)
	}

	if errors.Is(err, ErrUserNotExist) {
		return nil, errors.Join(ErrBadForm, ErrIncorrectCredentials)
	}

	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(details.PlaintextPassword)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, errors.Join(ErrBadForm, ErrIncorrectCredentials)
		}
		return nil, fmt.Errorf("CompareHashAndPassword: %w", err)
	}

	return user, nil
}

func (us *UserService) Close() error {
	return ErrNotImplemented
}
