package ui

import (
	"strconv"
	"time"
	"yapp/handler"
	"yapp/service"
)

type PostProps struct {
	AuthorUsername    string
	AuthorDisplayName string
	Content           string
	PostedWhen        time.Time
	Link              string
}

func FromPost(author *service.User, post *service.Post) PostProps {
	return PostProps{
		AuthorUsername:    author.Username,
		AuthorDisplayName: author.DisplayName,
		Content:           string(post.Content),
		PostedWhen:        post.Posted,
		Link:              getLink(post.ID),
	}
}

func getLink(id int64) string {
	return handler.RoutePost + "/" + strconv.FormatInt(id, 10)
}

func (p *PostProps) AuthorName() string {
	if p.AuthorDisplayName == "" {
		return p.AuthorUsername
	}

	return p.AuthorDisplayName
}

type SessionProps struct {
	LoggedIn        bool
	Username        string
	DisplayName     string
	EmailAddress    string
	RegisteredSince time.Time
}

func FromUser(user *service.User) SessionProps {
	if user == nil {
		return SessionProps{}
	}

	return SessionProps{
		LoggedIn:        true,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		EmailAddress:    user.EmailAddress,
		RegisteredSince: user.RegisteredAt,
	}
}

func (p *SessionProps) Name() string {
	if p.DisplayName == "" {
		return p.Username
	}

	return p.DisplayName
}
