package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// MapItem represents a key-value pair in an ordered map.
type MapItem struct {
	Key   interface{}
	Value interface{}
}

// MapSlice is a slice of MapItem that preserves order when marshaling/unmarshaling YAML.
type MapSlice []MapItem

// UnmarshalYAML implements the yaml.Unmarshaler interface for MapSlice.
func (ms *MapSlice) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("expected mapping node, got %v", node.Kind)
	}

	*ms = make(MapSlice, 0, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		var key, value interface{}
		if err := node.Content[i].Decode(&key); err != nil {
			return err
		}
		if err := node.Content[i+1].Decode(&value); err != nil {
			return err
		}
		*ms = append(*ms, MapItem{Key: key, Value: value})
	}
	return nil
}

// MarshalYAML implements the yaml.Marshaler interface for MapSlice.
func (ms MapSlice) MarshalYAML() (interface{}, error) {
	node := &yaml.Node{Kind: yaml.MappingNode}
	for _, item := range ms {
		keyNode := &yaml.Node{}
		if err := keyNode.Encode(item.Key); err != nil {
			return nil, err
		}
		valueNode := &yaml.Node{}
		if err := valueNode.Encode(item.Value); err != nil {
			return nil, err
		}
		node.Content = append(node.Content, keyNode, valueNode)
	}
	return node, nil
}

func LoadConfig(data []byte) (MapSlice, error) {
	var out MapSlice
	if err := yaml.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return out, nil
}

func SaveConfig(c MapSlice) ([]byte, error) {
	return yaml.Marshal(c)
}

func Get(c MapSlice, key string) (interface{}, bool) {
	for _, item := range c {
		if k, ok := item.Key.(string); ok && k == key {
			return item.Value, true
		}
	}
	return nil, false
}

func Merge(base, overrides MapSlice) MapSlice {
	seen := make(map[string]bool)
	var out MapSlice
	for _, item := range base {
		k, ok := item.Key.(string)
		if !ok {
			out = append(out, item)
			continue
		}
		seen[k] = true
		if v, found := getKey(overrides, k); found {
			out = append(out, MapItem{Key: k, Value: v})
		} else {
			out = append(out, item)
		}
	}
	for _, item := range overrides {
		k, ok := item.Key.(string)
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, item)
	}
	return out
}

func getKey(c MapSlice, key string) (interface{}, bool) {
	for _, item := range c {
		if k, ok := item.Key.(string); ok && k == key {
			return item.Value, true
		}
	}
	return nil, false
}
