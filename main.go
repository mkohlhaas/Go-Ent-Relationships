package main

import (
	"context"
	"fmt"
	"log"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"

	"ent-relationships/ent"
	"ent-relationships/ent/migrate"
)

func main() {
	// Open SQLite database (file-backed, persists across runs)
	db, err := sql.Open(dialect.SQLite, "file:ent.db?_fk=1")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	client := ent.NewClient(ent.Driver(db))
	defer client.Close()

	ctx := context.Background()

	// Run migrations
	if err := client.Schema.Create(ctx, migrate.WithDropIndex(true), migrate.WithDropColumn(true)); err != nil {
		log.Fatal("migration failed:", err)
	}

	fmt.Println("=== ENT RELATIONSHIP PATTERNS DEMO ===")

	// --- Pattern 1: O2O Two Types ---
	fmt.Println("--- Pattern 1: O2O Two Types (User ↔ Card) ---")
	user1 := client.User.Create().SetName("Alice").SetAge(30).SaveX(ctx)
	card1 := client.Card.Create().SetNumber("1234").SetOwner(user1).SaveX(ctx)
	fmt.Printf("User: %s, Card: %s\n", user1.Name, card1.Number)
	cardFromUser := user1.QueryCard().OnlyX(ctx)
	fmt.Printf("User.QueryCard(): %s\n", cardFromUser.Number)
	ownerFromCard := card1.QueryOwner().OnlyX(ctx)
	fmt.Printf("Card.QueryOwner(): %s\n", ownerFromCard.Name)

	// --- Pattern 2: O2O Same Type (Linked List) ---
	fmt.Println("\n--- Pattern 2: O2O Same Type (Linked List) ---")
	head := client.Node.Create().SetValue(1).SaveX(ctx)
	curr := head
	for i := 2; i <= 5; i++ {
		curr = client.Node.Create().SetValue(i).SetPrev(curr).SaveX(ctx)
	}
	// Traverse forward
	fmt.Print("Forward: ")
	for n := head; n != nil; n = n.QueryNext().FirstX(ctx) {
		fmt.Printf("%d ", n.Value)
	}
	fmt.Println()

	// --- Pattern 3: O2O Bidirectional (Spouse) ---
	fmt.Println("\n--- Pattern 3: O2O Bidirectional (Spouse) ---")
	a := client.SpouseUser.Create().SetName("Alice").SetAge(30).SaveX(ctx)
	b := client.SpouseUser.Create().SetName("Bob").SetAge(32).SetSpouse(a).SaveX(ctx)
	fmt.Printf("%s's spouse: %s\n", a.Name, a.QuerySpouse().OnlyX(ctx).Name)
	fmt.Printf("%s's spouse: %s\n", b.Name, b.QuerySpouse().OnlyX(ctx).Name)

	// --- Pattern 4: O2M Two Types (User → Pets) ---
	fmt.Println("\n--- Pattern 4: O2M Two Types (User → Pets) ---")
	u := client.PetUser.Create().SetName("Carol").SetAge(25).SaveX(ctx)
	p1 := client.Pet.Create().SetName("Whiskers").SetOwner(u).SaveX(ctx)
	_ = client.Pet.Create().SetName("Fluffy").SetOwner(u).SaveX(ctx)
	pets := u.QueryPets().AllX(ctx)
	fmt.Printf("%s has %d pets: ", u.Name, len(pets))
	for _, p := range pets {
		fmt.Printf("%s ", p.Name)
	}
	fmt.Println()
	fmt.Printf("%s's owner: %s\n", p1.Name, p1.QueryOwner().OnlyX(ctx).Name)

	// --- Pattern 5: O2M Same Type (Tree) ---
	fmt.Println("\n--- Pattern 5: O2M Same Type (Tree) ---")
	root := client.TreeNode.Create().SetValue(10).SaveX(ctx)
	n1 := client.TreeNode.Create().SetValue(5).SetParent(root).SaveX(ctx)
	_ = client.TreeNode.Create().SetValue(15).SetParent(root).SaveX(ctx)
	n3 := client.TreeNode.Create().SetValue(3).SetParent(n1).SaveX(ctx)
	fmt.Printf("Root: %d, Children: ", root.Value)
	children := root.QueryChildren().AllX(ctx)
	for _, c := range children {
		fmt.Printf("%d ", c.Value)
	}
	fmt.Println()
	fmt.Printf("Node %d's parent: %d\n", n3.Value, n3.QueryParent().OnlyX(ctx).Value)

	// --- Pattern 6: M2M Two Types (Group ↔ Members) ---
	fmt.Println("\n--- Pattern 6: M2M Two Types (Group ↔ Members) ---")
	g1 := client.Group.Create().SetName("Admins").SaveX(ctx)
	g2 := client.Group.Create().SetName("Developers").SaveX(ctx)
	gu1 := client.Member.Create().SetName("Dave").SetAge(28).AddGroups(g1, g2).SaveX(ctx)
	_ = client.Member.Create().SetName("Eve").SetAge(30).AddGroups(g1).SaveX(ctx)
	groups := gu1.QueryGroups().AllX(ctx)
	fmt.Printf("%s belongs to: ", gu1.Name)
	for _, g := range groups {
		fmt.Printf("%s ", g.Name)
	}
	fmt.Println()
	members := g1.QueryMembers().AllX(ctx)
	fmt.Printf("Group %s has members: ", g1.Name)
	for _, m := range members {
		fmt.Printf("%s ", m.Name)
	}
	fmt.Println()

	// --- Pattern 7: M2M Same Type (Following/Followers) ---
	fmt.Println("\n--- Pattern 7: M2M Same Type (Following/Followers) ---")
	f1 := client.FollowUser.Create().SetName("Frank").SetAge(35).SaveX(ctx)
	_ = client.FollowUser.Create().SetName("Grace").SetAge(29).AddFollowers(f1).SaveX(ctx)
	_ = client.FollowUser.Create().SetName("Henry").SetAge(40).AddFollowers(f1).SaveX(ctx)
	following := f1.QueryFollowing().AllX(ctx)
	followers := f1.QueryFollowers().AllX(ctx)
	fmt.Printf("%s follows: ", f1.Name)
	for _, u := range following {
		fmt.Printf("%s ", u.Name)
	}
	fmt.Println()
	fmt.Printf("%s followed by: ", f1.Name)
	for _, u := range followers {
		fmt.Printf("%s ", u.Name)
	}
	fmt.Println()

	// --- Pattern 8: M2M Bidirectional (Friends) ---
	fmt.Println("\n--- Pattern 8: M2M Bidirectional (Friends) ---")
	fr1 := client.FriendUser.Create().SetName("Iris").SetAge(27).SaveX(ctx)
	fr2 := client.FriendUser.Create().SetName("Jack").SetAge(33).AddFriends(fr1).SaveX(ctx)
	_ = client.FriendUser.Create().SetName("Kate").SetAge(25).AddFriends(fr1).SaveX(ctx)
	friends1 := fr1.QueryFriends().AllX(ctx)
	friends2 := fr2.QueryFriends().AllX(ctx)
	fmt.Printf("%s's friends: ", fr1.Name)
	for _, f := range friends1 {
		fmt.Printf("%s ", f.Name)
	}
	fmt.Println()
	fmt.Printf("%s's friends: ", fr2.Name)
	for _, f := range friends2 {
		fmt.Printf("%s ", f.Name)
	}
	fmt.Println()

	fmt.Println("\n=== ALL PATTERNS WORKING ===")
}
