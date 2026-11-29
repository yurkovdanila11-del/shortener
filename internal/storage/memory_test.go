package storage

import (
	"errors"
	"testing"
)

func TestSaveGetList(t *testing.T) {
	m := NewMemory()
	id, err := m.Save("u1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.Get(id)
	if err != nil || got != "https://example.com" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	if l := m.ListByUser("u1"); len(l) != 1 || l[0].ID != id {
		t.Fatalf("unexpected list: %+v", l)
	}
	if l := m.ListByUser("u2"); len(l) != 0 {
		t.Fatalf("u2 must have no links: %+v", l)
	}
}

func TestGetNotFound(t *testing.T) {
	if _, err := NewMemory().Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestUniqueIDs(t *testing.T) {
	m := NewMemory()
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id, err := m.Save("u", "https://example.com")
		if err != nil {
			t.Fatal(err)
		}
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
	}
}
