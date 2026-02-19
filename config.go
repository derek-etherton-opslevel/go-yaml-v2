package main

import (
        "fmt"

        "gopkg.in/yaml.v3"
)

// Config wraps a yaml.Node that represents a mapping (!!map)
type Config struct {
        node *yaml.Node
}

func LoadConfig(data []byte) (*Config, error) {
        var doc yaml.Node
        if err := yaml.Unmarshal(data, &doc); err != nil {
                return nil, fmt.Errorf("unmarshal config: %w", err)
        }
        // doc is a DocumentNode containing a single mapping node
        if len(doc.Content) == 0 {
                return nil, fmt.Errorf("empty document")
        }
        mapNode := doc.Content[0]
        if mapNode.Kind != yaml.MappingNode {
                return nil, fmt.Errorf("expected mapping node, got %v", mapNode.Kind)
        }
        return &Config{node: mapNode}, nil
}

func SaveConfig(c *Config) ([]byte, error) {
        return yaml.Marshal(c.node)
}

func Get(c *Config, key string) (interface{}, bool) {
        // In yaml.Node, mapping content is stored as alternating key-value pairs
        for i := 0; i < len(c.node.Content); i += 2 {
                if c.node.Content[i].Value == key {
                        // Decode the value node into interface{}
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
        result := &Config{
                node: &yaml.Node{
                        Kind: yaml.MappingNode,
                        Tag:  "!!map",
                },
        }

        // Process base keys, replacing values from overrides if found
        for i := 0; i < len(base.node.Content); i += 2 {
                key := base.node.Content[i].Value
                seen[key] = true

                // Check if this key exists in overrides
                overrideValue := getKeyNode(overrides, key)
                if overrideValue != nil {
                        result.node.Content = append(result.node.Content, base.node.Content[i], overrideValue)
                } else {
                        result.node.Content = append(result.node.Content, base.node.Content[i], base.node.Content[i+1])
                }
        }

        // Add new keys from overrides that weren't in base
        for i := 0; i < len(overrides.node.Content); i += 2 {
                key := overrides.node.Content[i].Value
                if !seen[key] {
                        seen[key] = true
                        result.node.Content = append(result.node.Content, overrides.node.Content[i], overrides.node.Content[i+1])
                }
        }

        return result
}

func getKeyNode(c *Config, key string) *yaml.Node {
        for i := 0; i < len(c.node.Content); i += 2 {
                if c.node.Content[i].Value == key {
                        return c.node.Content[i+1]
                }
        }
        return nil
}
