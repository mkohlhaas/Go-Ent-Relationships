# The 4 Decisions When Writing Ent Edge Code

Every `edge.To` or `edge.From` line in your schema is a combination of **4 binary choices**:

| Decision | Options | Controls |
|----------|---------|----------|
| **1. Direction** | `To` / `From` | Who "owns" the relation; where FK lives |
| **2. Cardinality** | `Unique()` / (none) | One vs Many on **this** side |
| **3. Join Table** | `Through(...)` / (none) | M2M with extra fields vs implicit join |
| **4. Target Type** | Same / Different | Self-referential vs cross-entity |

---

## Decision Matrix for the Owner Side (`edge.To`)

| Pattern | 1. Dir | 2. Unique | 3. Through | 4. Target | Code |
|---------|--------|-----------|------------|-----------|------|
| **O2O Two Types** | `To` | ✅ | ❌ | Different | `edge.To("card", Card.Type).Unique()` |
| **O2O Same Type** | `To` | ✅ | ❌ | Same | `edge.To("next", Node.Type).Unique()` |
| **O2O Bidirectional** | `To` | ✅ | ❌ | Same | `edge.To("spouse", User.Type).Unique()` |
| **O2M Two Types** | `To` | ❌ | ❌ | Different | `edge.To("pets", Pet.Type)` |
| **O2M Same Type** | `To` | ❌ | ❌ | Same | `edge.To("children", Node.Type)` |
| **M2M Two Types** | `To` | ❌ | ❌ | Different | `edge.To("users", User.Type)` |
| **M2M Same Type** | `To` | ❌ | ❌ | Same | `edge.To("following", User.Type)` |
| **M2M Bidirectional** | `To` | ❌ | ❌ | Same | `edge.To("friends", User.Type)` |
| **M2M + Fields** | `To` | ❌ | ✅ | Any | `edge.To("likes", Tweet.Type).Through("likes", Like.Type)` |

---

## Decision Matrix for the Inverse Side (`edge.From`)

| Pattern | 1. Dir | 2. Unique | 3. Through | 4. Target | Code |
|---------|--------|-----------|------------|-----------|------|
| **O2O Two Types** | `From` | ✅ | ❌ | Different | `edge.From("owner", User.Type).Ref("card").Unique()` |
| **O2O Same Type** | `From` | ✅ | ❌ | Same | `.From("prev").Unique()` (chained) |
| **O2M Two Types** | `From` | ✅ | ❌ | Different | `edge.From("owner", User.Type).Ref("pets").Unique()` |
| **O2M Same Type** | `From` | ✅ | ❌ | Same | `.From("parent").Unique()` (chained) |
| **M2M Two Types** | `From` | ❌ | ❌ | Different | `edge.From("groups", Group.Type).Ref("users")` |
| **M2M Same Type** | `From` | ❌ | ❌ | Same | `.From("followers")` (chained) |
| **Bidirectional** | — | — | — | — | **No `From` needed!** |

---

## Quick Reference Card

```
+------------------------------------------------------------------+
|                      WRITING edge.To                             |
+--------+----------+----------+--------+--------------------------+
| Unique?| Through? | Target?  | Result | Pattern                  |
+--------+----------+----------+--------+--------------------------+
|  yes   |   no     | Different| O2O own| User->Card               |
|  yes   |   no     | Same     | O2O self| Node->next, Spouse       |
|  no    |   no     | Different| O2M own| User->Pets               |
|  no    |   no     | Same     | O2M self| Node->children           |
|  no    |   no     | Different| M2M own| Group->Users             |
|  no    |   no     | Same     | M2M self| User->following,         |
|        |          |          |        |   User->friends          |
|  no    |   yes    | Any      | M2M+data| User->Tweets via         |
|        |          |          |        |   Like edge schema       |
+--------+----------+----------+--------+--------------------------+
```

```
+------------------------------------------------------------------+
|                      WRITING edge.From                           |
+--------+----------+----------+--------+--------------------------+
| Unique?| Through? | Target?  | Result | Pattern                  |
+--------+----------+----------+--------+--------------------------+
|  yes   |   no     | Different| O2O inv| Card->owner              |
|  yes   |   no     | Same     | O2O inv| Node->prev (chained)     |
|  yes   |   no     | Different| M2O inv| Pet->owner               |
|  yes   |   no     | Same     | M2O inv| Node->parent             |
|  no    |   no     | Different| M2M inv| User->groups             |
|  no    |   no     | Same     | M2M inv| User->followers          |
|  --    |   --     |   --     |  N/A   | Bidirectional:           |
|        |          |          |        | NO From NEEDED           |
+--------+----------+----------+--------+--------------------------+
```

---

## Chained Syntax = Two Decisions at Once

For **same-type** patterns, the chained `.From()` on a `To` builder makes **both sides' decisions** in one line:

```go
// O2O Same Type (Node.next <-> Node.prev)
edge.To("next", Node.Type).Unique().From("prev").Unique()
//   ^ Decision 1: To          ^ Decision 2: Unique
//                              ^ Decision 1: From        ^ Decision 2: Unique
//                              (Decision 4: Same type inferred)

// O2M Same Type (Node.children <-> Node.parent)
edge.To("children", Node.Type).From("parent").Unique()
//   ^ To, no Unique            ^ From, Unique

// M2M Same Type (User.following <-> User.followers)
edge.To("following", User.Type).From("followers")
//   ^ To, no Unique            ^ From, no Unique
```

---

## The "Through" Decision

| If you need... | Use `Through` |
|----------------|---------------|
| Extra fields on M2M (e.g., `created_at`, `role`) | Yes |
| Future-proofing: might change O2M->M2M later | Yes |
| Plain M2M, no extra data | No (implicit join table) |
| O2O or O2M | Not applicable |

```go
// M2M with edge schema (extra fields)
edge.To("liked_tweets", Tweet.Type).Through("likes", Like.Type)

// O2M via join table (for future M2M migration)
edge.To("tweets", Tweet.Type).Through("user_tweets", UserTweet.Type)
```

---

## Summary: 4 Questions -> 1 Line of Code

When you type `edge.`, ask:

1. **`To` or `From`?** -- Am I the owner (FK here) or the inverse?
2. **`Unique()`?** -- Does *this* side have **one** or **many**?
3. **`Through(...)`?** -- Do I need an explicit join table with fields?
4. **Same type?** -- Is the target `MyType.Type` or `OtherType.Type`?

That's it. The 8 patterns in the docs are just the **named outcomes** of these 4 decisions.
