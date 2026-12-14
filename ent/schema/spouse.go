package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ============================================================================
// PATTERN 3: O2O Bidirectional (User ↔ User via "spouse")
// ============================================================================
// PRIMITIVE COMPOSITION:
//   edge.To("spouse", User.Type).Unique()   --(1) To + Unique
//   NO edge.From needed! Ent infers symmetry.
//
// DOCS: https://entgo.io/docs/schema-edges/#o2o-bidirectional
// KEY INSIGHT: Single edge name works BOTH directions.
//   a.QuerySpouse() → b
//   b.QuerySpouse() → a
// SQL: Single FK column (spouse_id) with self-referential FK.
// ============================================================================

// SpouseUser holds the schema definition for the User entity (spouse example).
type SpouseUser struct {
	ent.Schema
}

func (SpouseUser) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Int("age"),
	}
}

func (SpouseUser) Edges() []ent.Edge {
	return []ent.Edge{
		// PRIMITIVE 1: To + Unique = "I have one spouse"
		// NO From() — Ent makes this symmetric automatically
		edge.To("spouse", SpouseUser.Type).Unique(),
	}
}
