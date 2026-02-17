package main

import (
        "fmt"

        "gopkg.in/yaml.v3"
)

// Config represents an ordered map using yaml.Node
type Config struct {
        node *yaml.Node
}

func LoadConfig(data []byte) (*Config, error) {
        var node yaml.Node
        if err := yaml.Unmarshal(data, &node); err != nil {
                return nil, fmt.Errorf("unmarshal config: %w", err)
        }
        // The root is a DocumentNode, we want the first content which is the actual mapping
        if len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
                return nil, fmt.Errorf("expected mapping node")
        }
        return &Config{node: node.Content[0]}, nil
}

func SaveConfig(c *Config) ([]byte, error) {
        // Wrap the mapping node in a document node for marshaling
        doc := &yaml.Node{
                Kind:    yaml.DocumentNode,
                Content: []*yaml.Node{c.node},
        }
        return yaml.Marshal(doc)
}

func Get(c *Config, key string) (interface{}, bool) {
        // In a MappingNode, Content alternates: [key1, value1, key2, value2, ...]
        for i := 0; i < len(c.node.Content); i += 2 {
                if c.node.Content[i].Value == key {
                        // Decode the value node into an interface{}
                        var val interface{}
                        if err := c.node.Content[i+1].Decode(&val); err != nil {
                                return nil, false
                        }
                        return val, true
                }
        }
        return nil, false
}

func Merge(base, overrides *Config) *Config {
        seen := make(map[string]bool)
        result := &yaml.Node{
                Kind: yaml.MappingNode,
        }

        // Process base keys
        for i := 0; i < len(base.node.Content); i += 2 {
                keyNode := base.node.Content[i]
                valueNode := base.node.Content[i+1]
                key := keyNode.Value
                seen[key] = true

                // Check if this key exists in overrides
                if overrideValue := getValueNode(overrides, key); overrideValue != nil {
                        result.Content = append(result.Content, keyNode, overrideValue)
                } else {
                        result.Content = append(result.Content, keyNode, valueNode)
                }
        }

        // Add keys that are only in overrides
        for i := 0; i < len(overrides.node.Content); i += 2 {
                keyNode := overrides.node.Content[i]
                valueNode := overrides.node.Content[i+1]
                key := keyNode.Value
                if !seen[key] {
                        result.Content = append(result.Content, keyNode, valueNode)
                }
        }

        return &Config{node: result}
}

func getValueNode(c *Config, key string) *yaml.Node {
        for i := 0; i < len(c.node.Content); i += 2 {
                if c.node.Content[i].Value == key {
                        return c.node.Content[i+1]
                }
        }
        return nil
}
