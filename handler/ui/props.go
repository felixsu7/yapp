package ui

import (
	"strconv"
	"time"

	"yapp/handler"
	"yapp/models"
)

type PostProps struct {
	AuthorUsername    string
	AuthorDisplayName string
	Content           string
	PostedWhen        time.Time
	Link              string
}

func FromPost(author *models.User, post *models.Post) PostProps {
	return PostProps{
		AuthorUsername:    author.Username,
		AuthorDisplayName: author.DisplayName.V,
		Content:           string(post.Content),
		PostedWhen:        post.PostedAt,
		Link:              getLink(post.ID),
	}
}

func getLink(id int32) string {
	return handler.RoutePost + "/" + strconv.FormatInt(int64(id), 10)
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

func FromUser(user *models.User) SessionProps {
	if user == nil {
		return SessionProps{}
	}

	return SessionProps{
		LoggedIn:        true,
		Username:        user.Username,
		DisplayName:     user.DisplayName.V,
		EmailAddress:    user.Email.V,
		RegisteredSince: user.CreatedAt,
	}
}

func (p *SessionProps) Name() string {
	if p.DisplayName == "" {
		return p.Username
	}

	return p.DisplayName
}
