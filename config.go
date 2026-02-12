package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func LoadConfig(data []byte) (*yaml.Node, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	// The root node is a document node, we want the actual content (mapping node)
	if len(root.Content) == 0 {
		return &yaml.Node{Kind: yaml.MappingNode}, nil
	}
	return root.Content[0], nil
}

func SaveConfig(c *yaml.Node) ([]byte, error) {
	// Wrap the mapping node in a document node for marshaling
	root := &yaml.Node{
		Kind:    yaml.DocumentNode,
		Content: []*yaml.Node{c},
	}
	return yaml.Marshal(root)
}

func Get(c *yaml.Node, key string) (interface{}, bool) {
	if c.Kind != yaml.MappingNode {
		return nil, false
	}
	// In a mapping node, content alternates: key, value, key, value...
	for i := 0; i < len(c.Content); i += 2 {
		if i+1 < len(c.Content) {
			keyNode := c.Content[i]
			valueNode := c.Content[i+1]
			if keyNode.Value == key {
				// Convert the value node to a Go value
				var v interface{}
				if err := valueNode.Decode(&v); err == nil {
					return v, true
				}
				return valueNode.Value, true
			}
		}
	}
	return nil, false
}

func Merge(base, overrides *yaml.Node) *yaml.Node {
	if base.Kind != yaml.MappingNode || overrides.Kind != yaml.MappingNode {
		return base
	}

	seen := make(map[string]bool)
	result := &yaml.Node{
		Kind: yaml.MappingNode,
	}

	// Process base keys, replacing with override values where present
	for i := 0; i < len(base.Content); i += 2 {
		if i+1 >= len(base.Content) {
			break
		}
		keyNode := base.Content[i]
		valueNode := base.Content[i+1]

		key := keyNode.Value
		seen[key] = true

		// Check if this key exists in overrides
		if overrideValue := getKeyNode(overrides, key); overrideValue != nil {
			result.Content = append(result.Content, keyNode, overrideValue)
		} else {
			result.Content = append(result.Content, keyNode, valueNode)
		}
	}

	// Add keys that only exist in overrides
	for i := 0; i < len(overrides.Content); i += 2 {
		if i+1 >= len(overrides.Content) {
			break
		}
		keyNode := overrides.Content[i]
		valueNode := overrides.Content[i+1]

		key := keyNode.Value
		if !seen[key] {
			seen[key] = true
			result.Content = append(result.Content, keyNode, valueNode)
		}
	}

	return result
}

func getKeyNode(c *yaml.Node, key string) *yaml.Node {
	if c.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(c.Content); i += 2 {
		if i+1 < len(c.Content) {
			keyNode := c.Content[i]
			valueNode := c.Content[i+1]
			if keyNode.Value == key {
				return valueNode
			}
		}
	}
	return nil
}
