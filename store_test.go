package main

import "testing"

func TestAddAndList(t *testing.T) {
	s := NewStore()
	for _, it := range []Item{{"washer", 12}, {"bolt", 40}} {
		if err := s.Add(it); err != nil {
			t.Fatalf("Add(%v): %v", it, err)
		}
	}
	got := s.List()
	if len(got) != 2 || got[0].Name != "bolt" || got[1].Name != "washer" {
		t.Fatalf("List() = %v, want bolt then washer", got)
	}
}

func TestAddRejects(t *testing.T) {
	s := NewStore()
	if err := s.Add(Item{Name: "", Quantity: 1}); err == nil {
		t.Error("empty name was accepted")
	}
	if err := s.Add(Item{Name: "nut", Quantity: -1}); err == nil {
		t.Error("negative quantity was accepted")
	}
	if err := s.Add(Item{Name: "nut", Quantity: 1}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Add(Item{Name: "nut", Quantity: 2}); err == nil {
		t.Error("duplicate name was accepted")
	}
}
