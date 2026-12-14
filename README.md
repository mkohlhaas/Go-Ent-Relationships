# Ent Relationship Patterns — Learning Project

This project demonstrates all **8 relationship patterns** from the [official Ent documentation](https://entgo.io/docs/schema-edges/#relationship), organized by the **4 primitive edge types** that compose them.

## The Core Insight

| **Primitive** | **Code** | **Meaning** |
|--------------|----------|-------------|
| **P1** | `edge.To("X", T.Type).Unique()` | "I own **one** X" (O2O owner, O2M owner) |
| **P2** | `edge.To("X", T.Type)` | "I own **many** X" (M2M owner, O2M owner) |
| **P3** | `edge.From("Y", T.Type).Ref("X").Unique()` | "I belong to **one** Y (inverse)" |
| **P4** | `edge.From("Y", T.Type).Ref("X")` | "I belong to **many** Y (inverse)" |

> **All 8 patterns are compositions of these 4 primitives.** The docs categorize by *relationship shape*; the primitives are *what you type*.

---

## Pattern → Primitive Mapping

| # | Docs Pattern | Schema File | Composition | Key Feature |
|---|--------------|-------------|-------------|-------------|
| 1 | **O2O Two Types** | `user.go` | P1 + P3 | Two schemas, explicit inverse |
| 2 | **O2O Same Type** | `node.go` | P1 + P3 (chained) | Self-ref, asymmetric (`next`/`prev`) |
| 3 | **O2O Bidirectional** | `spouse.go` | **P1 only** | Self-ref, symmetric — *single edge does both directions* |
| 4 | **O2M Two Types** | `pet.go` | P1 + P3 | Two schemas, `Pet` has `Unique()` |
| 5 | **O2M Same Type** | `tree.go` | P1 + P3 (chained) | Self-ref, `children`/`parent` |
| 6 | **M2M Two Types** | `group.go` | P2 + P4 | Two schemas, join table |
| 7 | **M2M Same Type** | `follow.go` | P2 + P4 (chained) | Self-ref, `following`/`followers` |
| 8 | **M2M Bidirectional** | `friend.go` | **P2 only** | Self-ref, symmetric — *single edge does both directions* |

---

## Chained Syntax (Same-Type Patterns)

For self-referential patterns (2, 5, 7), Ent supports a **chained builder** that defines both edges in one declaration:

```go
// Instead of two separate edges:
edge.To("next", Node.Type).Unique(),
edge.From("prev", Node.Type).Ref("next").Unique(),

// You can write:
edge.To("next", Node.Type).Unique().From("prev").Unique()
```

This expands to the same two primitives (P1+P3, P1+P3, P2+P4 respectively).

---

## Bidirectional Patterns (3 & 8) — The Magic

**No `edge.From` needed.** Define only `edge.To` and Ent infers symmetry:

```go
// O2O Bidirectional (spouse)
edge.To("spouse", User.Type).Unique()

// M2M Bidirectional (friends)
edge.To("friends", User.Type)
```

**SQL difference:**
- O2O: Single FK column (`spouse_id`) on the same table
- M2M: Single join table (`user_friends`) with `(user_id, friend_id)`

Ent **automatically maintains symmetry** — adding A→B also adds B→A.

---

## Running the Demo

```bash
go run main.go
```

Output shows all 8 patterns working with real queries.

---

## Schema Files

| File | Pattern | Types Involved |
|------|---------|----------------|
| `user.go` | O2O Two Types | `User`, `Card` |
| `node.go` | O2O Same Type | `Node` (self) |
| `spouse.go` | O2O Bidirectional | `SpouseUser` (self) |
| `pet.go` | O2M Two Types | `PetUser`, `Pet` |
| `tree.go` | O2M Same Type | `TreeNode` (self) |
| `group.go` | M2M Two Types | `Group`, `Member` |
| `follow.go` | M2M Same Type | `FollowUser` (self) |
| `friend.go` | M2M Bidirectional | `FriendUser` (self) |

---

## Key Takeaways

1. **Design in patterns** (8 shapes) — matches how you think about data
2. **Implement in primitives** (4 builders) — matches what Ent accepts
3. **Bidirectional = single edge** — not two edges with same name; Ent handles symmetry
4. **Chained syntax** — sugar for same-type patterns; expands to two primitives
5. **`Unique()` is the switch** — distinguishes O2O/O2M (owner side) and O2O/M2O (inverse side)

---

## Official Docs Reference

All patterns correspond directly to these sections:
- [O2O Two Types](https://entgo.io/docs/schema-edges/#o2o-two-types)
- [O2O Same Type](https://entgo.io/docs/schema-edges/#o2o-same-type)
- [O2O Bidirectional](https://entgo.io/docs/schema-edges/#o2o-bidirectional)
- [O2M Two Types](https://entgo.io/docs/schema-edges/#o2m-two-types)
- [O2M Same Type](https://entgo.io/docs/schema-edges/#o2m-same-type)
- [M2M Two Types](https://entgo.io/docs/schema-edges/#m2m-two-types)
- [M2M Same Type](https://entgo.io/docs/schema-edges/#m2m-same-type)
- [M2M Bidirectional](https://entgo.io/docs/schema-edges/#m2m-bidirectional)

---

## Quick Reference: `DECISIONS.md`

See [`DECISIONS.md`](DECISIONS.md) for the **4-decision framework** with:

- **Decision tables** for `edge.To` and `edge.From` (all 8 patterns)
- **Quick reference cards** (ASCII tables you can print)
- **Chained syntax breakdown** — how one line makes 4 decisions
- **`Through` decision guide** — when to use explicit join tables
