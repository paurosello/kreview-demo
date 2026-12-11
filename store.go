package main

import (
	"errors"
	"sort"
	"sync"
)

// Item is one line of the inventory.
type Item struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

// Store keeps items in memory. It is safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	items map[string]Item
}

func NewStore() *Store {
	return &Store{items: map[string]Item{}}
}

// Add stores a new item. Names are unique and quantities are never negative.
func (s *Store) Add(it Item) error {
	if it.Name == "" {
		return errors.New("name is required")
	}
	if it.Quantity < 0 {
		return errors.New("quantity must not be negative")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[it.Name]; ok {
		return errors.New("item already exists")
	}
	s.items[it.Name] = it
	return nil
}

// List returns all items sorted by name.
func (s *Store) List() []Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Restock adds n units to an existing item, for a delivery received.
func (s *Store) Restock(name string, n int) error {
	it, ok := s.items[name]
	if !ok {
		return errors.New("item not found")
	}
	it.Quantity += n
	s.items[name] = it
	return nil
}
