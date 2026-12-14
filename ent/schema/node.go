package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 2: O2O Same Type (Linked List: Node.next ↔ Node.prev)
// ============================================================================
// PRIMITIVE COMPOSITION (chained syntax):
//   edge.To("next", Node.Type).Unique().From("prev").Unique()
//   Expands to:
//     edge.To("next", Node.Type).Unique()                    --(1) To + Unique
//     edge.From("prev", Node.Type).Ref("next").Unique()      --(3) From + Ref + Unique
//
// DOCS: https://entgo.io/docs/schema-edges/#o2o-same-type
// ============================================================================

// Node holds the schema definition for the Node entity.
type Node struct {
	ent.Schema
}

func (Node) Fields() []ent.Field {
	return []ent.Field{
		field.Int("value"),
	}
}

func (Node) Edges() []ent.Edge {
	return []ent.Edge{
		// Chained syntax: defines BOTH edges in one builder
		// PRIMITIVE 1 + PRIMITIVE 3 (self-referential)
		edge.To("next", Node.Type).
			Unique().
			From("prev").
			Unique(),
	}
}
