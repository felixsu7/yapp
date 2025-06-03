package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Session holds the schema definition for the Session entity.
type Session struct {
	ent.Schema
}

// Fields of the Session.
func (Session) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("owner_id", uuid.New()).Immutable().Unique(),
		field.String("token").Sensitive().Immutable().Unique(),

		// Only stored server-side, never send this to the client-side.
		// field.String("secondaryToken").Sensitive().Immutable(),

		field.Time("created_at").Immutable(),
		field.Time("expires_at").Immutable(),
	}
}

// Edges of the Session.
func (Session) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).Field("owner_id").Required().Unique().Immutable(),
	}
}
