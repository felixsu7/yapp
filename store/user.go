package store

import (
	"errors"
	"regexp"
)

var usernameValidator = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

var (
	ErrEmailRequired          = errors.New("email required")
	ErrEmailUsed              = errors.New("email is already used")
	ErrInvalidEmail           = errors.New("invalid email")
	ErrInvalidUsername        = errors.New("invalid username")
	ErrPasswordFieldNotFilled = errors.New("password field not filled")
	ErrPasswordTooLong        = errors.New("password is too long")
	ErrPasswordTooShort       = errors.New("password is too short")
	ErrSessionInvalid         = errors.New("session invalid")
	ErrUserExist              = errors.New("user already does exist")
	ErrUserNotExist           = errors.New("user does not exist")
	ErrUsernameFieldNotFilled = errors.New("username field not filled")
	ErrUsernameTooLong        = errors.New("username too long")
	ErrUsernameTooShort       = errors.New("username too short")
	ErrWrongPassword          = errors.New("wrong password")
)

//
// type UIFormError struct {
// 	Errs   []error
// 	Values url.Values
// }
//
// func (errs UIFormError) Error() string {
// 	return errors.Join(errs.Errs...).Error()
// }
//
// func (errs UIFormError) Unwrap() []error {
// 	return errs.Errs
// }
//
// func (errs UIFormError) Is(target error) bool {
// 	for _, err := range errs.Errs {
// 		if errors.Is(err, target) {
// 			return false
// 		}
// 	}
// 	return false
// }
//
// type UserForm struct {
// 	Username          string
// 	Email             string
// 	PlaintextPassword string
// 	DisplayName       string
// }
//
// func (uf UserForm) Values() url.Values {
// 	values := make(url.Values)
// 	values.Set("username", uf.Username)
// 	values.Set("email", uf.Email)
// 	values.Set("password", uf.PlaintextPassword)
// 	values.Set("display_name", uf.DisplayName)
// 	return values
// }
//
// /*
// RegisterUser is a wrapper function for registering an user, intended to be called directly with form values.
// This does not create a new session for the new user.
//
// Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
// Returns ErrUserExist if there is already an user associated with the provided username.
// Returns ErrEmailRequired if Config.Emails.RequiredOnRegistration is true and email is empty.
// Returns ErrInvalidEmail if email is not empty but is invalid.
// Returns ErrEmailUsed if Config.Emails.AllowMultipleUsersOnOneEmail is false and there is already an user associated with the provided email.
// ErrUsernameTooShort, ErrUsernameTooLong, ErrPasswordTooShort, ErrPasswordTooLong, pretty self-explanatory.
// */
// func (s *Store) RegisterUser(
// 	ctx context.Context, form UserForm,
// ) (*models.User, error) {
// 	errs := make([]error, 0)
// 	if form.Username == "" {
// 		errs = append(errs, ErrUsernameFieldNotFilled)
// 	}
//
// 	if form.PlaintextPassword == "" {
// 		errs = append(errs, ErrPasswordFieldNotFilled)
// 	}
//
// 	if !usernameValidator.MatchString(form.Username) {
// 		errs = append(errs, ErrInvalidUsername)
// 	}
//
// 	if form.Email == "" && s.Config.Emails.RequiredOnRegistration {
// 		errs = append(errs, ErrEmailRequired)
// 	}
//
// 	if form.Email != "" {
// 		if _, err := mail.ParseAddress(form.Email); err != nil {
// 			errs = append(errs, ErrInvalidEmail)
// 		}
// 	}
//
// 	if len(form.Username) < s.Config.Usernames.MinLength {
// 		errs = append(errs, ErrUsernameTooShort)
// 	}
// 	if len(form.Username) > s.Config.Usernames.MaxLength {
// 		errs = append(errs, ErrUsernameTooLong)
// 	}
//
// 	if len(form.PlaintextPassword) < s.Config.Passwords.MinLength {
// 		errs = append(errs, ErrPasswordTooShort)
// 	}
// 	if len(form.PlaintextPassword) > s.Config.Passwords.MaxLength {
// 		errs = append(errs, ErrPasswordTooLong)
// 	}
//
// 	if len(errs) != 0 {
// 		return nil, UIFormError{Errs: errs, Values: form.Values()}
// 	}
//
// 	existingUsername, err := models.Users.Query(models.SelectWhere.Users.Username.EQ(form.Username)).Exists(ctx, s)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if existingUsername {
// 		errs = append(errs, ErrUserExist)
// 	}
//
// 	if form.Email != "" && !s.Config.Emails.AllowMultipleUsersOnOneEmail {
// 		existingEmail, err := models.Users.Query(models.SelectWhere.Users.Email.EQ(form.Email)).Exists(ctx, s)
// 		if err != nil {
// 			return nil, err
// 		}
// 		if existingEmail {
// 			errs = append(errs, ErrEmailUsed)
// 		}
// 	}
//
// 	if len(errs) != 0 {
// 		return nil, UIFormError{Errs: errs, Values: form.Values()}
// 	}
//
// 	passwordHash, err := bcrypt.GenerateFromPassword([]byte(form.PlaintextPassword), bcrypt.DefaultCost)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	now := time.Now()
// 	user, err := models.Users.Insert(&models.UserSetter{
// 		Username:     &form.Username,
// 		Email:        &sql.Null[string]{V: form.Email, Valid: true},
// 		PasswordHash: &passwordHash,
// 		DisplayName:  &sql.Null[string]{V: form.DisplayName, Valid: true},
// 		CreatedAt:    &now,
// 		LastSeen:     &now,
// 	}).One(ctx, s)
//
// 	return user, err
// }
//
// /*
// LoginUser is wrapper function for checking if the provided credentials is correct, this does not create a new session for the user if it is successful, callers should be careful to not directly tell the client these errors, instead, present a generic error.
//
// Returns ErrFieldNotFilled if username and/or plaintextPassword is empty; callers need to distinguish the missing values.
// Returns ErrUserNotExist if the username does not correspond to any registered user.
// Returns ErrWrongPassword if the password is incorrect.
// */
// func (s *Store) LoginUser(
// 	ctx context.Context, form UserForm,
// ) (*models.User, error) {
// 	errs := make([]error, 0)
// 	if form.Username == "" {
// 		errs = append(errs, ErrUsernameFieldNotFilled)
// 	}
//
// 	if form.PlaintextPassword == "" {
// 		errs = append(errs, ErrPasswordFieldNotFilled)
// 	}
//
// 	if len(errs) != 0 {
// 		return nil, UIFormError{Errs: errs, Values: form.Values()}
// 	}
//
// 	user, err := models.Users.Query(models.SelectWhere.Users.Username.EQ(form.Username)).One(ctx, s)
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			return nil, UIFormError{Errs: []error{ErrUserNotExist}, Values: form.Values()}
// 		}
//
// 		return nil, err
// 	}
// 	err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(form.PlaintextPassword))
// 	if err != nil {
// 		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
// 			return nil, UIFormError{Errs: []error{ErrWrongPassword}, Values: form.Values()}
// 		}
//
// 		return nil, err
// 	}
//
// 	return user, nil
// }
