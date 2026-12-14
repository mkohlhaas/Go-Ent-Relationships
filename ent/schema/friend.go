package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 8: M2M Bidirectional (User.friends ↔ User.friends)
// ============================================================================
// PRIMITIVE COMPOSITION:
//   edge.To("friends", User.Type)   --(2) To (no Unique)
//   NO edge.From needed! Ent infers symmetry.
//
// DOCS: https://entgo.io/docs/schema-edges/#m2m-bidirectional
// KEY INSIGHT: Single edge name works BOTH directions.
//   a.QueryFriends() → [b]
//   b.QueryFriends() → [a]
// SQL: Single join table (user_friends) with (user_id, friend_id).
//      Ent maintains symmetry: inserting A→B also inserts B→A.
// ============================================================================

// FriendUser holds the schema definition for the User entity (friends example).
type FriendUser struct {
	ent.Schema
}

func (FriendUser) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (FriendUser) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 2: To (no Unique) = "I have many friends"
		// NO From() — Ent makes this symmetric automatically
		edge.To("friends", FriendUser.Type),
	}
}
