package models

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"yapp/database"
)

const PostDataFormat = "data/posts/post_%d.json" // TEMPORARY

type PostID uint64 // TODO use UUIDs.

type Post struct {
	ID       PostID
	AuthorID UserID
	Content  []byte

	CreationTime time.Time
}

func NewPost(id PostID) Post {
	return Post{
		ID:           id,
		Content:      make([]byte, 0),
		CreationTime: time.Now(),
	}
}

func (p *Post) Load(ctx context.Context, db *database.Database) error {
	filename := fmt.Sprintf(PostDataFormat, p.ID)

	body, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, p)
	if err != nil {
		return err
	}

	return nil
}

func (p *Post) Save(ctx context.Context, db *database.Database) error {
	filename := fmt.Sprintf(PostDataFormat, p.ID)

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	body, err := json.Marshal(p)
	if err != nil {
		return err
	}

	_, err = f.Write(body)
	if err != nil {
		return err
	}

	return nil
}

func (p *Post) Validate(ctx context.Context) error {
	// For now
	return nil
}
