package main

import (
        "fmt"

        "gopkg.in/yaml.v3"
)

func LoadConfig(data []byte) (*yaml.Node, error) {
        var out yaml.Node
        if err := yaml.Unmarshal(data, &out); err != nil {
                return nil, fmt.Errorf("unmarshal config: %w", err)
        }
        return &out, nil
}

func SaveConfig(c *yaml.Node) ([]byte, error) {
        return yaml.Marshal(c)
}

func Get(c *yaml.Node, key string) (interface{}, bool) {
        mapping := c
        if c.Kind == yaml.DocumentNode && len(c.Content) > 0 {
                mapping = c.Content[0]
        }
        if mapping.Kind != yaml.MappingNode {
                return nil, false
        }
        for i := 0; i < len(mapping.Content); i += 2 {
                if mapping.Content[i].Value == key {
                        var value interface{}
                        if err := mapping.Content[i+1].Decode(&value); err == nil {
                                return value, true
                        }
                }
        }
        return nil, false
}

func Merge(base, overrides *yaml.Node) *yaml.Node {
        baseMapping := base
        if base.Kind == yaml.DocumentNode && len(base.Content) > 0 {
                baseMapping = base.Content[0]
        }
        overridesMapping := overrides
        if overrides.Kind == yaml.DocumentNode && len(overrides.Content) > 0 {
                overridesMapping = overrides.Content[0]
        }

        if baseMapping.Kind != yaml.MappingNode || overridesMapping.Kind != yaml.MappingNode {
                return base
        }

        seen := make(map[string]bool)
        result := &yaml.Node{
                Kind: yaml.MappingNode,
        }

        // Process base keys
        for i := 0; i < len(baseMapping.Content); i += 2 {
                keyNode := baseMapping.Content[i]
                valueNode := baseMapping.Content[i+1]
                key := keyNode.Value
                seen[key] = true

                // Check if this key exists in overrides
                if overrideValue := getKeyNode(overridesMapping, key); overrideValue != nil {
                        result.Content = append(result.Content, keyNode, overrideValue)
                } else {
                        result.Content = append(result.Content, keyNode, valueNode)
                }
        }

        // Add keys from overrides that don't exist in base
        for i := 0; i < len(overridesMapping.Content); i += 2 {
                keyNode := overridesMapping.Content[i]
                valueNode := overridesMapping.Content[i+1]
                key := keyNode.Value
                if !seen[key] {
                        seen[key] = true
                        result.Content = append(result.Content, keyNode, valueNode)
                }
        }

        // Wrap in document node if base was a document
        if base.Kind == yaml.DocumentNode {
                return &yaml.Node{
                        Kind:    yaml.DocumentNode,
                        Content: []*yaml.Node{result},
                }
        }

        return result
}

func getKeyNode(mapping *yaml.Node, key string) *yaml.Node {
        if mapping.Kind != yaml.MappingNode {
                return nil
        }
        for i := 0; i < len(mapping.Content); i += 2 {
                if mapping.Content[i].Value == key {
                        return mapping.Content[i+1]
                }
        }
        return nil
}
