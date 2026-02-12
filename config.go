package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func LoadConfig(data []byte) (*yaml.Node, error) {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	// Return the document node (first content item which is the mapping)
	if len(node.Content) > 0 {
		return node.Content[0], nil
	}
	return &node, nil
}

func SaveConfig(node *yaml.Node) ([]byte, error) {
	// Wrap in a document node if it isn't already
	if node.Kind != yaml.DocumentNode {
		doc := &yaml.Node{
			Kind:    yaml.DocumentNode,
			Content: []*yaml.Node{node},
		}
		return yaml.Marshal(doc)
	}
	return yaml.Marshal(node)
}

func Get(node *yaml.Node, key string) (interface{}, bool) {
	if node.Kind != yaml.MappingNode {
		return nil, false
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			// Decode the value node into an interface{}
			var val interface{}
			if err := node.Content[i+1].Decode(&val); err == nil {
				return val, true
			}
			return nil, false
		}
	}
	return nil, false
}

func Merge(base, overrides *yaml.Node) *yaml.Node {
	if base.Kind != yaml.MappingNode || overrides.Kind != yaml.MappingNode {
		return base
	}

	result := &yaml.Node{
		Kind:    yaml.MappingNode,
		Content: []*yaml.Node{},
	}

	seen := make(map[string]bool)

	// Process base keys
	for i := 0; i < len(base.Content); i += 2 {
		keyNode := base.Content[i]
		valueNode := base.Content[i+1]
		key := keyNode.Value
		seen[key] = true

		// Check if override exists
		overrideValue := getKey(overrides, key)
		if overrideValue != nil {
			result.Content = append(result.Content, keyNode, overrideValue)
		} else {
			result.Content = append(result.Content, keyNode, valueNode)
		}
	}

	// Add new keys from overrides
	for i := 0; i < len(overrides.Content); i += 2 {
		keyNode := overrides.Content[i]
		valueNode := overrides.Content[i+1]
		key := keyNode.Value
		if !seen[key] {
			result.Content = append(result.Content, keyNode, valueNode)
		}
	}

	return result
}

func getKey(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
