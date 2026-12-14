package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 1: O2O Two Types (User ↔ Card)
// ============================================================================
// PRIMITIVE COMPOSITION:
//   User:  edge.To("card", Card.Type).Unique()          --(1) To + Unique
//   Card:  edge.From("owner", User.Type).Ref("card").Unique()  --(3) From + Ref + Unique
//
// DOCS: https://entgo.io/docs/schema-edges/#o2o-two-types
// ============================================================================

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 1: To + Unique = "I own one thing"
		edge.To("card", Card.Type).Unique(),
	}
}

// Card holds the schema definition for the Card entity.
type Card struct {
	ent.Schema
}

func (Card) Fields() []ent.Field {
	return []ent.Field{
		field.String("number"),
	}
}

func (Card) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 3: From + Ref + Unique = "I belong to one thing (inverse)"
		edge.From("owner", User.Type).Ref("card").Unique(),
	}
}
