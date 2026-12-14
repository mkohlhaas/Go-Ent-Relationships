package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 5: O2M Same Type (Tree: Node.children ↔ Node.parent)
// ============================================================================
// PRIMITIVE COMPOSITION (chained syntax):
//   edge.To("children", Node.Type).From("parent").Unique()
//   Expands to:
//     edge.To("children", Node.Type)                            --(2) To (no Unique)
//     edge.From("parent", Node.Type).Ref("children").Unique()   --(3) From + Ref + Unique
//
// DOCS: https://entgo.io/docs/schema-edges/#o2m-same-type
// ============================================================================

// TreeNode holds the schema definition for the Node entity (tree example).
type TreeNode struct {
	ent.Schema
}

func (TreeNode) Fields() []ent.Field {
	return []ent.Field{
		field.Int("value"),
	}
}

func (TreeNode) Edges() []ent.Edge {
	return []ent.Edge{
		// Chained syntax: defines BOTH edges in one builder
		// PRIMITIVE 2 + PRIMITIVE 3 (self-referential)
		edge.To("children", TreeNode.Type).
			From("parent").
			Unique(),
	}
}
