package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 6: M2M Two Types (Group ↔ Member)
// ============================================================================
// PRIMITIVE COMPOSITION:
//   Group: edge.To("members", Member.Type)                  --(2) To (no Unique)
//   Member: edge.From("groups", Group.Type).Ref("members")  --(4) From + Ref (no Unique)
//
// DOCS: https://entgo.io/docs/schema-edges/#m2m-two-types
// SQL: Join table (group_members) with two FKs, no unique constraints.
// ============================================================================

// Group holds the schema definition for the Group entity.
type Group struct {
	ent.Schema
}

func (Group) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
	}
}

func (Group) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 2: To (no Unique) = "I have many members"
		edge.To("members", Member.Type),
	}
}

// Member holds the schema definition for the Member entity (group example).
type Member struct {
	ent.Schema
}

func (Member) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (Member) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 4: From + Ref (no Unique) = "I belong to many groups (inverse)"
		edge.From("groups", Group.Type).Ref("members"),
	}
}
