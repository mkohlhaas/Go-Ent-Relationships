package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 4: O2M Two Types (User → Pets, Pet → Owner)
// ============================================================================
// PRIMITIVE COMPOSITION:
//   User:  edge.To("pets", Pet.Type)                          --(2) To (no Unique)
//   Pet:   edge.From("owner", User.Type).Ref("pets").Unique() --(3) From + Ref + Unique
//
// DOCS: https://entgo.io/docs/schema-edges/#o2m-two-types
// ============================================================================

// PetUser holds the schema definition for the User entity (pet example).
type PetUser struct {
	ent.Schema
}

func (PetUser) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (PetUser) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 2: To (no Unique) = "I own many things"
		edge.To("pets", Pet.Type),
	}
}

// Pet holds the schema definition for the Pet entity.
type Pet struct {
	ent.Schema
}

func (Pet) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
	}
}

func (Pet) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 3: From + Ref + Unique = "I belong to one owner (inverse)"
		edge.From("owner", PetUser.Type).Ref("pets").Unique(),
	}
}
