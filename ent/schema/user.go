package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()).Unique().Immutable().Default(uuid.New),
		field.String("username").Unique().NotEmpty(),
		field.Bytes("password_hash").NotEmpty(),
		field.String("bio").Optional(),
		field.String("display_name").Optional(),
		field.Time("creation").Default(time.Now),
		field.Time("last_seen").Default(time.Now),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
	}
}
