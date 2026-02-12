package main

import (
"fmt"

"gopkg.in/yaml.v3"
)

func LoadConfig(data []byte) (*yaml.Node, error) {
var doc yaml.Node
if err := yaml.Unmarshal(data, &doc); err != nil {
return nil, fmt.Errorf("unmarshal config: %w", err)
}
// Return the actual mapping node (skip document wrapper)
if len(doc.Content) > 0 {
return doc.Content[0], nil
}
return &yaml.Node{Kind: yaml.MappingNode}, nil
}

func SaveConfig(c *yaml.Node) ([]byte, error) {
// Wrap in document node for marshaling
doc := &yaml.Node{
Kind:    yaml.DocumentNode,
Content: []*yaml.Node{c},
}
return yaml.Marshal(doc)
}

func Get(c *yaml.Node, key string) (interface{}, bool) {
if c.Kind != yaml.MappingNode {
return nil, false
}
for i := 0; i < len(c.Content); i += 2 {
k := c.Content[i]
if k.Value == key {
var val interface{}
c.Content[i+1].Decode(&val)
return val, true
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

// Process base items
for i := 0; i < len(base.Content); i += 2 {
keyNode := base.Content[i]
valNode := base.Content[i+1]
key := keyNode.Value
seen[key] = true

// Check if key exists in overrides
if overrideVal, ok := getKeyNode(overrides, key); ok {
result.Content = append(result.Content, keyNode, overrideVal)
} else {
result.Content = append(result.Content, keyNode, valNode)
}
}

// Add new keys from overrides
for i := 0; i < len(overrides.Content); i += 2 {
keyNode := overrides.Content[i]
valNode := overrides.Content[i+1]
key := keyNode.Value
if !seen[key] {
result.Content = append(result.Content, keyNode, valNode)
}
}

return result
}

func getKey(c *yaml.Node, key string) (interface{}, bool) {
return Get(c, key)
}

func getKeyNode(node *yaml.Node, key string) (*yaml.Node, bool) {
if node.Kind != yaml.MappingNode {
return nil, false
}
for i := 0; i < len(node.Content); i += 2 {
k := node.Content[i]
if k.Value == key {
return node.Content[i+1], true
}
}
return nil, false
}
