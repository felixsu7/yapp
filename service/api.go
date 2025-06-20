package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"time"
	"yapp/queries"

	"golang.org/x/crypto/bcrypt"
)

var usernameValidator = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

var (
	ErrNotImplemented = errors.New("not implemented")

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

	ErrIncorrectCredentials = errors.New("incorrect credentials")

	ErrBadForm = errors.New("bad form")

	ErrPasswordFieldNotFilled = errors.New("password field not filled")
	ErrPasswordTooLong        = errors.New("password too long")
	ErrPasswordTooShort       = errors.New("password is too short")

	ErrUsernameFieldNotFilled = errors.New("username field not filled")
	ErrUsernameTooLong        = errors.New("username too long")
	ErrUsernameTooShort       = errors.New("username too short")

	ErrNotLoggedIn = errors.New("not logged in")
)

type Services struct {
	User    *UserService
	Session *SessionService
	Post    *PostService
	Board   *BoardService
	Config  *Config
}

func New(db *sql.DB, config *Config) (*Services, error) {
	user, err := NewUserService(db, config)
	if err != nil {
		return nil, fmt.Errorf("new user service: %w", err)
	}
	session, err := NewSessionService(db, config)
	if err != nil {
		return nil, fmt.Errorf("new session service: %w", err)
	}
	post, err := NewPostService(db, config)
	if err != nil {
		return nil, fmt.Errorf("new post service: %w", err)
	}
	board, err := NewBoardService(db, config)
	if err != nil {
		return nil, fmt.Errorf("new board service: %w", err)
	}

	return &Services{
		User:    user,
		Session: session,
		Post:    post,
		Board:   board,
		Config:  config,
	}, nil
}

func (s *Services) Init() error {
	return ErrNotImplemented
}

func (s *Services) Close() error {
	// return ErrNotImplemented
	return nil
}

type User struct {
	ID             int64
	Username       string
	EmailAddress   string
	PasswordHash   []byte
	DisplayName    string
	RegisteredAt   time.Time
	CurrentSession string
}

type UserRegisterForm struct {
	Username          string
	EmailAddress      string
	PlaintextPassword string
	DisplayName       string
}

type UserLogin struct {
	Username          string
	PlaintextPassword string
}

type UserService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config

	cache           map[int64]*User
	usernameMapping map[string]int64
}

func NewUserService(db *sql.DB, config *Config) (*UserService, error) {
	return &UserService{
		queries: queries.New(db),
		db:      db,
		config:  config,

		cache:           make(map[int64]*User),
		usernameMapping: make(map[string]int64),
	}, nil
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

func (us *UserService) Create(ctx context.Context, details *UserRegisterForm) (*User, error) {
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

	if details.EmailAddress == "" && us.config.Emails.RequiredOnRegistration {
		errs = append(errs, ErrEmailRequired)
	}

	if details.EmailAddress != "" {
		if _, err := mail.ParseAddress(details.EmailAddress); err != nil {
			errs = append(errs, ErrInvalidEmail)
		}
	}

	if len(details.Username) < us.config.Usernames.MinLength {
		errs = append(errs, ErrUsernameTooShort)
	}
	if len(details.Username) > us.config.Usernames.MaxLength {
		errs = append(errs, ErrUsernameTooLong)
	}

	if len(details.PlaintextPassword) < us.config.Passwords.MinLength {
		errs = append(errs, ErrPasswordTooShort)
	}
	if len(details.PlaintextPassword) > us.config.Passwords.MaxLength {
		errs = append(errs, ErrPasswordTooLong)
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return nil, errors.Join(errs...)
	}

	_, err := us.GetByUsername(ctx, details.Username)
	if err != nil && !errors.Is(err, ErrUserNotExist) {
		return nil, fmt.Errorf("determine if user exists: %w", err)
	}
	if err == nil {
		errs = append(errs, ErrUserExist)
	}

	if details.EmailAddress != "" && !us.config.Emails.AllowMultipleUsersOnOneEmail {
		existingEmails, err := us.queries.GetUsersByEmail(ctx, details.EmailAddress)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("determine if email is used: %w", err)
		}
		if len(existingEmails) != 0 {
			errs = append(errs, ErrEmailUsed)
		}
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return nil, errors.Join(errs...)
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

func (us *UserService) Authenticate(ctx context.Context, details *UserLogin) (*User, error) {
	errs := make([]error, 0)
	if details.Username == "" {
		errs = append(errs, ErrUsernameFieldNotFilled)
	}

	if details.PlaintextPassword == "" {
		errs = append(errs, ErrPasswordFieldNotFilled)
	}

	if len(errs) != 0 {
		errs = append(errs, ErrBadForm)
		return nil, errors.Join(errs...)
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

type Session struct {
	Token   string
	OwnerID int64
	Issued  time.Time
	Expires time.Time
}

func loadSession(rawSession queries.Session) Session {
	return Session{
		Token:   rawSession.Token,
		OwnerID: rawSession.OwnerID,
		Issued:  rawSession.IssuedAt,
		Expires: rawSession.ExpiresAt,
	}
}

type SessionService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config
	cache   map[string]*Session
}

func NewSessionService(db *sql.DB, config *Config) (*SessionService, error) {
	return &SessionService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[string]*Session),
	}, nil
}

func (ss *SessionService) Issue(ctx context.Context, user *User) (*Session, error) {
	if user.CurrentSession != "" {
		_, err := ss.queries.GetSessionByToken(ctx, user.CurrentSession)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("determine if user has session: %w", err)
		}
		if err == nil {
			return nil, ErrSessionExist
		}
	}

	issuedAt := time.Now()
	expiresAt := issuedAt.Add(ss.config.Sessions.ExpirationDuration)
	token := newToken()
	identifiers := make([]byte, 0)

	rawSession, err := ss.queries.IssueSession(ctx, queries.IssueSessionParams{
		Token:       token,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		OwnerID:     user.ID,
		Identifiers: identifiers,
	})
	if err != nil {
		return nil, fmt.Errorf("IssueSession: %w", err)
	}

	// _, err = ss.queries.UpdateUserSession(ctx, queries.UpdateUserSessionParams{
	// 	CurrentSession: rawSession.Token,
	// 	ID:             user.ID,
	// })
	// if err != nil {
	// 	return nil, fmt.Errorf("set user session to new session: %w", err)
	// }
	//
	// user.CurrentSession = rawSession.Token
	//
	session := loadSession(rawSession)

	return &session, nil
}

func (ss *SessionService) GetByToken(ctx context.Context, token string) (*Session, error) {
	if token == "" {
		return nil, ErrNotLoggedIn
	}
	rawSession, err := ss.queries.GetSessionByToken(ctx, token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetByToken: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotExist
	}

	if rawSession.Expired {
		return nil, ErrSessionExpired
	}

	session := loadSession(rawSession)
	if err := ss.EnforceExpiry(ctx, &session); err != nil {
		if errors.Is(err, ErrSessionExpired) {
			return nil, fmt.Errorf("session was already expired: %w", err)
		}
		return nil, fmt.Errorf("enforcing expiry on GetByToken: %w", err)
	}
	return &session, nil
}

func (ss *SessionService) EnforceExpiry(ctx context.Context, session *Session) error {
	if session.Expires.Before(time.Now()) {
		err := ss.Expire(ctx, session)
		if err != nil {
			return fmt.Errorf("enforcing expiry: %w", err)
		}
		return ErrSessionExpired
	}
	return nil
}

func (ss *SessionService) Expire(ctx context.Context, session *Session) error {
	// _, err := ss.queries.UpdateUserSession(ctx, queries.UpdateUserSessionParams{
	// 	CurrentSession: "",
	// 	ID:             session.OwnerID,
	// })
	// if err != nil && !errors.Is(err, sql.ErrNoRows) {
	// 	return fmt.Errorf("set user session to empty: %w", err)
	// }
	// if errors.Is(err, sql.ErrNoRows) {
	// 	return ErrUserNotExist
	// }
	//
	err := ss.queries.ExpireSession(ctx, session.Token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("ExpireSession query: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSessionNotExist
	}

	return nil
}

func (ss *SessionService) Close() error {
	return ErrNotImplemented
}

type Post struct {
	ID       int64
	Content  []byte
	Posted   time.Time
	AuthorID int64
	BoardID  string
}

type NewPost struct {
	Content []byte
	BoardID string
}

type PostFilter struct {
	BoardID string
	Limit   int
	Offset  int
	// SortOption ???
}

type PostService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config
	cache   map[int64]*Post
}

func NewPostService(db *sql.DB, config *Config) (*PostService, error) {
	return &PostService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[int64]*Post),
	}, nil
}

func loadPost(rawPost queries.Post) Post {
	return Post{
		ID:       rawPost.ID,
		Content:  rawPost.Content,
		Posted:   rawPost.PostedAt,
		AuthorID: rawPost.AuthorID,
		BoardID:  rawPost.BoardID,
	}
}

func (ps *PostService) Create(ctx context.Context, author *User, post *NewPost) (*Post, error) {
	rawPost, err := ps.queries.CreatePost(ctx, queries.CreatePostParams{
		Content:    post.Content,
		PostedAt:   time.Now(),
		AuthorID:   author.ID,
		BoardID:    "index",
		ReplyingTo: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("CreatePost query: %w", err)
	}

	newPost := loadPost(rawPost)
	return &newPost, nil
}

func (ps *PostService) GetByID(ctx context.Context, id int64) (*Post, error) {
	rawPost, err := ps.queries.GetPostById(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("GetPostById query: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPostNotFound
	}

	post := loadPost(rawPost)
	return &post, nil
}

func (ps *PostService) GetMany(ctx context.Context, filter *PostFilter) ([]*Post, error) {
	if filter.Offset < 0 || filter.Limit < 0 {
		return nil, errors.Join(ErrBadForm, ErrInvalidLimitOffset)
	}

	rawPosts, err := ps.queries.PaginateNewestPosts(ctx, queries.PaginateNewestPostsParams{
		BoardID: filter.BoardID,
		Limit:   int64(filter.Limit),
		Offset:  int64(filter.Offset),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("PaginateNewestPosts query: %w", err)
	}

	posts := make([]*Post, len(rawPosts))
	for i, rawPost := range rawPosts {
		post := loadPost(rawPost)
		posts[i] = &post
	}

	return posts, nil
}

func (ps *PostService) PostCount(ctx context.Context, boardID string) (int, error) {
	count, err := ps.queries.PostCount(ctx, boardID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("PostCount query: %w", err)
	}

	return int(count), nil
}

func (ps *PostService) Close() error {
	return ErrNotImplemented
}

type Board struct {
	ID          string
	Name        string
	Description string
	Category    string
}

type BoardService struct {
	queries *queries.Queries
	db      *sql.DB
	config  *Config
	cache   map[string]*Board
}

func NewBoardService(db *sql.DB, config *Config) (*BoardService, error) {
	return &BoardService{
		queries: queries.New(db),
		db:      db,
		config:  config,
		cache:   make(map[string]*Board),
	}, nil
}

func (bs *BoardService) Close() error {
	return ErrNotImplemented
}
