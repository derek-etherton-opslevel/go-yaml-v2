package main

import (
        "fmt"

        "gopkg.in/yaml.v3"
)

// MapItem is a key-value pair that preserves insertion order when
// marshaling and unmarshaling YAML maps.
type MapItem struct {
        Key, Value interface{}
}

// MapSlice is an ordered list of MapItems that encodes and decodes as a
// YAML mapping while preserving key order, replacing the yaml.v2
// yaml.MapSlice type which was removed in yaml.v3.
type MapSlice []MapItem

// MarshalYAML implements yaml.Marshaler for MapSlice, encoding the slice as
// an ordered YAML mapping node.
func (ms MapSlice) MarshalYAML() (interface{}, error) {
        node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
        for _, item := range ms {
                keyNode := &yaml.Node{}
                if err := keyNode.Encode(item.Key); err != nil {
                        return nil, err
                }
                valNode := &yaml.Node{}
                if err := valNode.Encode(item.Value); err != nil {
                        return nil, err
                }
                node.Content = append(node.Content, keyNode, valNode)
        }
        return node, nil
}

// UnmarshalYAML implements yaml.Unmarshaler for MapSlice, decoding an ordered
// YAML mapping into the slice while preserving key order.
func (ms *MapSlice) UnmarshalYAML(value *yaml.Node) error {
        if value.Kind != yaml.MappingNode {
                return fmt.Errorf("unmarshal MapSlice: expected mapping node, got %v", value.Kind)
        }
        *ms = make(MapSlice, 0, len(value.Content)/2)
        for i := 0; i+1 < len(value.Content); i += 2 {
                var key, val interface{}
                if err := value.Content[i].Decode(&key); err != nil {
                        return err
                }
                if err := value.Content[i+1].Decode(&val); err != nil {
                        return err
                }
                *ms = append(*ms, MapItem{Key: key, Value: val})
        }
        return nil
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
