package models

import (
	"context"

	"yapp/database"
)

// Models can load and save themselves as well as validating their current fields.
type Model interface {
	Load(ctx context.Context, db *database.Database) error
	Save(ctx context.Context, db *database.Database) error

	Validate(ctx context.Context) error
}
