package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 7: M2M Same Type (User.following ↔ User.followers)
// ============================================================================
// PRIMITIVE COMPOSITION (chained syntax):
//   edge.To("following", User.Type).From("followers")
//   Expands to:
//     edge.To("following", User.Type)                      --(2) To (no Unique)
//     edge.From("followers", User.Type).Ref("following")   --(4) From + Ref (no Unique)
//
// DOCS: https://entgo.io/docs/schema-edges/#m2m-same-type
// ============================================================================

// FollowUser holds the schema definition for the User entity (follow example).
type FollowUser struct {
	ent.Schema
}

func (FollowUser) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (FollowUser) Edges() []ent.Edge {
	return []ent.Edge{
		// Chained syntax: defines BOTH edges in one builder
		// PRIMITIVE 2 + PRIMITIVE 4 (self-referential)
		edge.To("following", FollowUser.Type).
			From("followers"),
	}
}
