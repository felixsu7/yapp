package storage

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"yapp/ent"
	"yapp/ent/session"
	"yapp/ent/user"
)

var (
	ErrEmailAlreadyUsed     = errors.New("email is already used")
	ErrPasswordTooLong      = errors.New("password is too long")
	ErrPasswordTooShort     = errors.New("password is too short")
	ErrSessionAlreadyExist  = errors.New("session already does exist")
	ErrSessionNotExist      = errors.New("session does not exist")
	ErrSessionNotExpiredYet = errors.New("session is not expired yet")
	ErrUserAlreadyExist     = errors.New("user already does exist")
	ErrUserNotExist         = errors.New("user does not exist")
	ErrWrongPassword        = errors.New("wrong password")
)

var tempKey = []byte("TEMPOARY_KEY_YAPP")

var expirationDuration = time.Hour * 24 * 7

type Storage struct {
	DB *ent.Client
}

func New(driver, dataSource string) (*Storage, error) {
	client, err := ent.Open(driver, dataSource)
	if err != nil {
		return nil, err
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	return &Storage{
		DB: client,
	}, nil
}

// NewSession associates a new session with user, will error if there is already a session associated with usee.
func (s *Storage) NewSession(ctx context.Context, user *ent.User) (*ent.Session, error) {
	existing, err := s.DB.Session.Query().Where(session.OwnerID(user.ID)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existing {
		return nil, ErrSessionAlreadyExist
	}

	createdAt := time.Now()
	expiresAt := createdAt.Add(expirationDuration)

	claims := &jwt.RegisteredClaims{
		Issuer:    "yapp",
		Subject:   "session",
		Audience:  jwt.ClaimStrings{user.ID.String()},
		IssuedAt:  jwt.NewNumericDate(createdAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(tempKey)
	if err != nil {
		return nil, err
	}

	session, err := s.DB.Session.Create().
		SetUser(user).
		SetOwnerID(user.ID).
		SetCreatedAt(createdAt).
		SetExpiresAt(expiresAt).
		SetToken(ss).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return session, nil
}

// Will not return a session if it is expired, and said session will be revoked as well.
func (s *Storage) SessionByToken(ctx context.Context, token *jwt.Token) (*ent.Session, error) {
	session, err := s.DB.Session.Query().Where(session.Token(token.Raw)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrSessionNotExist
		}

		return nil, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, session, false)

		return nil, err
	}

	return session, nil
}

// Will not return a session if it is expired, and said session will be revoked as well.
func (s *Storage) SessionByUser(ctx context.Context, user uuid.UUID) (*ent.Session, error) {
	session, err := s.DB.Session.Query().Where(session.OwnerID(user)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrSessionNotExist
		}

		return nil, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, session, false)

		return nil, err
	}

	return session, nil
}

// RevokeSession revokes session, will error if the session isn't expired yet, unless force is set to true.
func (s *Storage) RevokeSession(ctx context.Context, session *ent.Session, force bool) error {
	if !force && session.ExpiresAt.After(time.Now()) {
		return ErrSessionNotExpiredYet
	}

	err := s.DB.Session.DeleteOne(session).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

// UserBySession gets a User by a jwt.Token, it will not return a User if the session associated with token was already expired, and the said session will be revoked as well.
func (s *Storage) UserBySession(ctx context.Context, token *jwt.Token) (*ent.User, error) {
	user, err := s.DB.Session.Query().Where(session.Token(token.Raw)).QueryUser().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrUserNotExist
		}

		return nil, err
	}

	if user.Edges.Session.ExpiresAt.Before(time.Now()) {
		err := s.RevokeSession(ctx, user.Edges.Session, false)

		return nil, err
	}

	return user, nil
}

// This will not make a new session.
func (s *Storage) RegisterUser(
	ctx context.Context,
	username, email, displayName string,
	plaintextPassword []byte,
) (*ent.User, error) {
	existingUsername, err := s.DB.User.Query().Where(user.Username(username)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existingUsername {
		return nil, ErrUserAlreadyExist
	}

	existingEmail, err := s.DB.User.Query().Where(user.Email(email)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if existingEmail {
		return nil, ErrEmailAlreadyUsed
	}

	if len(plaintextPassword) < 8 {
		return nil, ErrPasswordTooShort
	}

	if len(plaintextPassword) > 72 {
		return nil, ErrPasswordTooLong
	}

	userCreator := s.DB.User.Create().
		SetUsername(username).
		SetEmail(email).
		SetDisplayName(displayName)

	passwordHash, err := bcrypt.GenerateFromPassword(plaintextPassword, bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	userCreator.SetPasswordHash(passwordHash)

	user, err := userCreator.Save(ctx)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// LoginUser simply returns the user if the provided username and password is correct.
// It does not do anything related to sessions.
// See [EnsureSession].
func (s *Storage) LoginUser(
	ctx context.Context,
	username string,
	plaintextPassword []byte,
) (*ent.User, error) {
	user, err := s.DB.User.Query().Where(user.Username(username)).Only(ctx)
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

// EnsureSession ensures that the user has a non-expired session unless there is unexpected error.
func (s *Storage) EnsureSession(ctx context.Context, user *ent.User) (*ent.Session, error) {
	session, err := s.SessionByUser(ctx, user.ID)
	if err != nil && !errors.Is(err, ErrSessionNotExist) {
		return nil, err
	}

	if errors.Is(err, ErrSessionNotExist) {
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

func ParseToken(ss string) (*jwt.Token, error) {
	token, err := jwt.Parse(ss,
		func(t *jwt.Token) (any, error) {
			return tempKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("yapp"),
		jwt.WithSubject("session"),
		jwt.WithIssuedAt(),
		jwt.WithExpirationRequired(),
		jwt.WithStrictDecoding(),
	)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Storage) Close() error {
	if err := s.DB.Close(); err != nil {
		return err
	}

	return nil
}
