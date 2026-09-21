package main

import (
	"math"
	"path/filepath"
	"testing"
)

func TestPutListAndQuery(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put(Vector{ID: "a", Values: []float64{1, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Vector{ID: "b", Values: []float64{0, 1, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Vector{ID: "c", Values: []float64{0.9, 0.1, 0}}); err != nil {
		t.Fatal(err)
	}
	vectors, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 3 {
		t.Fatalf("got %d vectors, want 3", len(vectors))
	}
	matches, err := store.Query([]float64{1, 0, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("got %d matches, want 2", len(matches))
	}
	if matches[0].ID != "a" || math.Abs(matches[0].Score-1) > 1e-9 {
		t.Fatalf("first match = %+v", matches[0])
	}
	if matches[1].ID != "c" {
		t.Fatalf("second match = %+v", matches[1])
	}
}

func TestQuerySkipsDifferentDimensions(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put(Vector{ID: "short", Values: []float64{1, 0}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Vector{ID: "long", Values: []float64{1, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	matches, err := store.Query([]float64{1, 0, 0}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].ID != "long" {
		t.Fatalf("matches = %+v", matches)
	}
}

func TestDeleteAndRejectBadVectors(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put(Vector{ID: "a", Values: []float64{1, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	removed, err := store.Delete("a")
	if err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("expected vector to be removed")
	}
	removed, err = store.Delete("a")
	if err != nil {
		t.Fatal(err)
	}
	if removed {
		t.Fatal("expected second delete to report missing")
	}
	if err := store.Put(Vector{ID: "bad", Values: []float64{0, 0, 0}}); err == nil {
		t.Fatal("expected zero vector to be rejected")
	}
	if err := store.Put(Vector{ID: "", Values: []float64{1}}); err == nil {
		t.Fatal("expected empty id to be rejected")
	}
}
