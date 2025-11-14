package serializer

import (
	"encoding/json"
	"fmt"
	"os"
)

type Serializer[V any] struct {
	filename string
	previous string
	mutated  bool
	value    *V
}

func New[V any](filename string, value *V) *Serializer[V] {
	return &Serializer[V]{filename: filename, value: value}
}

func (s *Serializer[V]) V() *V {
	return s.value
}

func (s *Serializer[V]) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.value)
}

func (s *Serializer[V]) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &s.value)
}

func (s *Serializer[V]) Read() error {
	data, err := os.ReadFile(s.filename)
	if err != nil {
		return fmt.Errorf("could not read file %s: %w", s.filename, err)
	}

	s.previous = string(data)

	if err := json.Unmarshal(data, &s.value); err != nil {
		return fmt.Errorf("could not unmarshal JSON from %s: %w", s.filename, err)
	}

	return nil
}

// Write returns true if the data was changed and therefore needs to be overwritten
func (s *Serializer[V]) Write() (bool, error) {
	data, err := json.MarshalIndent(s.value, "", "  ")
	if err != nil {
		return false, fmt.Errorf("could not marshal JSON: %w", err)
	}

	if s.previous == string(data) {
		return false, nil
	}

	if err := os.WriteFile(s.filename, data, 0644); err != nil {
		return true, fmt.Errorf("could not write file %s: %w", s.filename, err)
	}

	return true, nil
}
