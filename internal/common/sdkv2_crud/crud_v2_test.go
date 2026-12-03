package common

import "testing"

func TestParseID(t *testing.T) {
	if id, err := parseID[string]("abc"); err != nil || id != "abc" {
		t.Fatalf("string ID: got %q, %v", id, err)
	}
	if id, err := parseID[int]("42"); err != nil || id != 42 {
		t.Fatalf("int ID: got %d, %v", id, err)
	}
	if _, err := parseID[int]("abc"); err == nil {
		t.Fatal("a non-numeric ID must not reach an SDK call that takes an int")
	}
}
