package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
)

type Vector struct {
	ID     string    `json:"id"`
	Values []float64 `json:"values"`
}

type Match struct {
	ID    string
	Score float64
}

type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Put(v Vector) error {
	if err := validateVector(v); err != nil {
		return err
	}
	vectors, err := s.load()
	if err != nil {
		return err
	}
	replaced := false
	for i := range vectors {
		if vectors[i].ID == v.ID {
			vectors[i] = v
			replaced = true
			break
		}
	}
	if !replaced {
		vectors = append(vectors, v)
	}
	return s.save(vectors)
}

func (s *Store) List() ([]Vector, error) {
	return s.load()
}

func (s *Store) Delete(id string) (bool, error) {
	vectors, err := s.load()
	if err != nil {
		return false, err
	}
	kept := vectors[:0]
	removed := false
	for _, v := range vectors {
		if v.ID == id {
			removed = true
			continue
		}
		kept = append(kept, v)
	}
	if !removed {
		return false, nil
	}
	return true, s.save(kept)
}

func (s *Store) Query(values []float64, limit int) ([]Match, error) {
	if len(values) == 0 {
		return nil, errors.New("query vector is empty")
	}
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}
	var norm float64
	for _, x := range values {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("query vector contains a non-finite value")
		}
		norm += x * x
	}
	if norm == 0 {
		return nil, errors.New("query vector must not be all zeros")
	}
	vectors, err := s.load()
	if err != nil {
		return nil, err
	}
	matches := make([]Match, 0, len(vectors))
	for _, v := range vectors {
		if len(v.Values) != len(values) {
			continue
		}
		score, err := cosine(values, v.Values)
		if err != nil {
			return nil, err
		}
		matches = append(matches, Match{ID: v.ID, Score: score})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func validateVector(v Vector) error {
	if v.ID == "" {
		return errors.New("vector id is required")
	}
	if len(v.Values) == 0 {
		return fmt.Errorf("vector %q has no values", v.ID)
	}
	var norm float64
	for _, x := range v.Values {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return fmt.Errorf("vector %q contains a non-finite value", v.ID)
		}
		norm += x * x
	}
	if norm == 0 {
		return fmt.Errorf("vector %q must not be all zeros", v.ID)
	}
	return nil
}

func cosine(a, b []float64) (float64, error) {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0, errors.New("cosine is undefined for a zero vector")
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}

func (s *Store) load() ([]Vector, error) {
	f, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var vectors []Vector
	line := 0
	for scanner.Scan() {
		line++
		raw := scanner.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var v Vector
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if err := validateVector(v); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		vectors = append(vectors, v)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return vectors, nil
}

func (s *Store) save(vectors []Vector) error {
	tmp := s.path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	writer := bufio.NewWriter(f)
	enc := json.NewEncoder(writer)
	for _, v := range vectors {
		if err := enc.Encode(v); err != nil {
			f.Close()
			os.Remove(tmp)
			return err
		}
	}
	if err := writer.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.path)
}
