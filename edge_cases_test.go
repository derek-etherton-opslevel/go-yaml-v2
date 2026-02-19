package main

import (
"testing"
"gopkg.in/yaml.v3"
)

func TestEmptyConfig(t *testing.T) {
_, err := LoadConfig([]byte(""))
if err == nil {
t.Error("Expected error for empty config")
}
}

func TestBooleanValues(t *testing.T) {
// yaml.v3 follows YAML 1.2 spec, which only recognizes true/false as booleans
// yes/no/on/off are treated as strings in YAML 1.2
boolData := []byte("enabled: true\ndisabled: false\nyes_val: yes\nno_val: no")
cfg, err := LoadConfig(boolData)
if err != nil {
t.Fatalf("Failed to load boolean config: %v", err)
}

if v, ok := Get(cfg, "enabled"); !ok || v != true {
t.Errorf("enabled should be true, got %v", v)
}

if v, ok := Get(cfg, "disabled"); !ok || v != false {
t.Errorf("disabled should be false, got %v", v)
}

// In yaml.v3 (YAML 1.2), yes/no are strings, not booleans
if v, ok := Get(cfg, "yes_val"); !ok || v != "yes" {
t.Errorf("yes_val should be 'yes' (string), got %v", v)
}

if v, ok := Get(cfg, "no_val"); !ok || v != "no" {
t.Errorf("no_val should be 'no' (string), got %v", v)
}
}

func TestNumericValues(t *testing.T) {
numData := []byte("int: 42\nfloat: 3.14\nstring_num: \"123\"")
cfg, err := LoadConfig(numData)
if err != nil {
t.Fatalf("Failed to load numeric config: %v", err)
}

if v, ok := Get(cfg, "int"); !ok || v != 42 {
t.Errorf("int should be 42, got %v (%T)", v, v)
}

if v, ok := Get(cfg, "float"); !ok || v != 3.14 {
t.Errorf("float should be 3.14, got %v (%T)", v, v)
}

if v, ok := Get(cfg, "string_num"); !ok || v != "123" {
t.Errorf("string_num should be '123', got %v (%T)", v, v)
}
}

func TestNestedStructures(t *testing.T) {
nestedData := []byte(`
parent:
  child1: value1
  child2: value2
simple: test
`)
cfg, err := LoadConfig(nestedData)
if err != nil {
t.Fatalf("Failed to load nested config: %v", err)
}

v, ok := Get(cfg, "parent")
if !ok {
t.Fatal("parent key not found")
}

// v should be a map
m, ok := v.(map[string]interface{})
if !ok {
t.Fatalf("parent should be a map, got %T", v)
}

if m["child1"] != "value1" {
t.Errorf("parent.child1 should be 'value1', got %v", m["child1"])
}
}

func TestOrderPreservation(t *testing.T) {
orderData := []byte("z: 1\na: 2\nm: 3\nb: 4")
cfg, err := LoadConfig(orderData)
if err != nil {
t.Fatalf("Failed to load order test: %v", err)
}

out, err := SaveConfig(cfg)
if err != nil {
t.Fatalf("Failed to save config: %v", err)
}

// Parse and check order
var node yaml.Node
if err := yaml.Unmarshal(out, &node); err != nil {
t.Fatalf("Failed to parse saved config: %v", err)
}

doc := node.Content[0]
if doc.Content[0].Value != "z" || doc.Content[2].Value != "a" ||
   doc.Content[4].Value != "m" || doc.Content[6].Value != "b" {
t.Errorf("Order not preserved. Keys: %s, %s, %s, %s",
doc.Content[0].Value, doc.Content[2].Value,
doc.Content[4].Value, doc.Content[6].Value)
}
}
