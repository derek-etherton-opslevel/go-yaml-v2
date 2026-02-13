package main

import (
        "fmt"

        "gopkg.in/yaml.v3"
)

// MapSlice is used to preserve order when unmarshaling YAML mappings.
// In yaml.v2, this was a built-in type. In yaml.v3, we need to define it ourselves.
type MapSlice []MapItem

// MapItem represents a single key-value pair in a MapSlice.
type MapItem struct {
        Key, Value interface{}
}

// UnmarshalYAML implements the yaml.Unmarshaler interface for MapSlice.
func (ms *MapSlice) UnmarshalYAML(value *yaml.Node) error {
        if value.Kind != yaml.MappingNode {
                return fmt.Errorf("expected mapping node, got %v", value.Kind)
        }

        // In yaml.v3, mapping nodes have Content as alternating keys and values
        *ms = make(MapSlice, 0, len(value.Content)/2)
        for i := 0; i < len(value.Content); i += 2 {
                keyNode := value.Content[i]
                valueNode := value.Content[i+1]

                var key, val interface{}
                if err := keyNode.Decode(&key); err != nil {
                        return err
                }
                if err := valueNode.Decode(&val); err != nil {
                        return err
                }

                *ms = append(*ms, MapItem{Key: key, Value: val})
        }

        return nil
}

// MarshalYAML implements the yaml.Marshaler interface for MapSlice.
func (ms MapSlice) MarshalYAML() (interface{}, error) {
        // Create a Node with alternating key-value pairs
        node := &yaml.Node{
                Kind:    yaml.MappingNode,
                Content: make([]*yaml.Node, 0, len(ms)*2),
        }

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
