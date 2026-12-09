package main

import (
	"reflect"
	"testing"
)

// TestKeys_ReturnsAllKeysSorted verifies that Keys returns
// all stored keys as a slice sorted in ascending order.
func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("Charlie", "3")
	store.Set("Alpha", "22")
	store.Set("Bravo", "9")

	got := store.Keys()
	want := []string{"Alpha", "Bravo", "Charlie"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, Want = %v", got, want)
	}
}

// TestKeys_EmptyStore verifies that Keys returns
// an empty slice when the store has no keys.
func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore()
	got := store.Keys()

	store.Set("a", "one")

	if len(got) != 0 {
		t.Errorf("Keys() on empty store = %v, Want empty slice", got)
	}
}

// TestSetGet_RoundTrip verifies that Set stores a key-value pair
// and Get retrieves it accurately or reports missing keys.
func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore()
	store.Set("hello", "world")

	if val, ok := store.Get("hello"); !ok || val != "world" {
		t.Error("Get() failed")
	}

	if val, ok := store.Get("missing"); ok || val != "" {
		t.Error("Get() failed")
	}
}
