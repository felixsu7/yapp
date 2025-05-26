package models

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"yapp/database"
)

const UserDataFormat = "data/users/user_%d.json" // TEMPORARY

type UserID uint64 // TODO use UUIDs.

type User struct {
	ID           UserID
	Username     string
	PasswordHash []byte

	Bio         string
	DisplayName string

	CreationTime time.Time
	LastOnline   time.Time
}

func NewUser(id UserID) User {
	return User{
		ID:           id,
		PasswordHash: make([]byte, 0),

		CreationTime: time.Now(),
		LastOnline:   time.Now(),
	}
}

func (u *User) Load(ctx context.Context, db *database.Database) error {
	filename := fmt.Sprintf(UserDataFormat, u.ID)

	body, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, u)
	if err != nil {
		return err
	}

	return nil
}

func (u *User) Save(ctx context.Context, db *database.Database) error {
	filename := fmt.Sprintf(UserDataFormat, u.ID)

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	body, err := json.Marshal(u)
	if err != nil {
		return err
	}

	_, err = f.Write(body)
	if err != nil {
		return err
	}

	return nil
}

func (u *User) Validate(ctx context.Context) error {
	// For now
	return nil
}
