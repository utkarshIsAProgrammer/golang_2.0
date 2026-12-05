package main

import "fmt"

// Store holds data in a map
// with string keys and string values.
type Store struct {
	data map[string]string
}

func (s *Store) Get(key string) (string, bool) {
	return "", false
}

func (s *Store) Set(key, value string) (string, bool) {
	return "", false
}

// NewStore is a constructor function
// that initializes a Store and returns
// a pointer to it
func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func main() {
	store := NewStore()
	store.Set("key1", "value1")
	store.Get("key1")
	fmt.Println("Hello World!")
}
