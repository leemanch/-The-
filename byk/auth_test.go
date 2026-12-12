package main

import (
	"database/sql"
	"testing"
)

func TestMigrateLogins(t *testing.T) {
	testDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	old := db
	db = testDB
	t.Cleanup(func() { db.Close(); db = old })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	keys := []string{"admin\x00admin", "иванов\x00иван петр", "иванов иван\x00петр", "name_1"}
	for _, key := range keys {
		if _, err := db.Exec("INSERT INTO users(first,last,identity,salt,hash,created) VALUES('a','b',?,x'01',x'02',0)", key); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO admins(uid) VALUES(1)"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := migrateLogins(); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []string{"admin", "иванов иван петр", "иванов иван петр-3", "name_1"} {
		var got string
		if err := db.QueryRow("SELECT identity FROM users WHERE id=?", i+1).Scan(&got); err != nil || got != want {
			t.Fatalf("user %d: want %q, got %q, err %v", i+1, want, got, err)
		}
	}
}
