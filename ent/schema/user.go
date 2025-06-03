package schema

import (
	"net/mail"
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

var usernameValidator = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()).Unique().Immutable().Default(uuid.New),
		field.String("username").Unique().NotEmpty().Match(usernameValidator),
		field.String("email").Validate(func(email string) error {
			if email == "" {
				return nil
			}

			_, err := mail.ParseAddress(email)

			return err
		}),
		field.Bytes("password_hash").Sensitive().NotEmpty(),

		field.Uint64("permissions").Default(0),

		field.Text("bio").Optional(),
		field.String("display_name").Optional(),

		field.Time("created_at").Immutable().Default(time.Now),
		field.Time("last_seen").Default(time.Now),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.To("session", Session.Type).Unique(),
	}
}
