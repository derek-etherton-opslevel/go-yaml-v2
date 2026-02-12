package main

import (
"testing"

"gopkg.in/yaml.v3"
)

func TestLoadConfig(t *testing.T) {
data := []byte("a: 1\nb: 2\nc: 3")
cfg, err := LoadConfig(data)
if err != nil {
t.Fatalf("LoadConfig: %v", err)
}
if cfg.Kind != yaml.MappingNode {
t.Errorf("expected MappingNode, got %v", cfg.Kind)
}
if len(cfg.Content) != 6 { // 3 key-value pairs = 6 nodes
t.Errorf("expected 6 content nodes, got %d", len(cfg.Content))
}
if cfg.Content[0].Value != "a" || cfg.Content[2].Value != "b" || cfg.Content[4].Value != "c" {
t.Errorf("key order not preserved: %v", cfg.Content)
}
}

func TestSaveConfig(t *testing.T) {
data := []byte("name: test\nversion: \"2.0\"")
cfg, err := LoadConfig(data)
if err != nil {
t.Fatalf("LoadConfig: %v", err)
}
out, err := SaveConfig(cfg)
if err != nil {
t.Fatalf("SaveConfig: %v", err)
}
roundTrip, err := LoadConfig(out)
if err != nil {
t.Fatalf("LoadConfig round-trip: %v", err)
}
if len(roundTrip.Content) != 4 {
t.Errorf("round-trip length: got %d", len(roundTrip.Content))
}
}

func TestGet(t *testing.T) {
data := []byte("name: myapp\ncount: 42")
cfg, err := LoadConfig(data)
if err != nil {
t.Fatalf("LoadConfig: %v", err)
}
v, ok := Get(cfg, "name")
if !ok || v != "myapp" {
t.Errorf("Get(name): got %v, %v", v, ok)
}
v, ok = Get(cfg, "count")
if !ok || v != 42 {
t.Errorf("Get(count): got %v, %v", v, ok)
}
_, ok = Get(cfg, "missing")
if ok {
t.Error("Get(missing): expected false")
}
}

func TestMerge(t *testing.T) {
baseData := []byte("name: app\nenv: dev\nreplicas: 1")
ovData := []byte("env: prod\nreplicas: 5")

base, err := LoadConfig(baseData)
if err != nil {
t.Fatalf("LoadConfig base: %v", err)
}
ov, err := LoadConfig(ovData)
if err != nil {
t.Fatalf("LoadConfig overrides: %v", err)
}

merged := Merge(base, ov)
if len(merged.Content) != 6 { // 3 key-value pairs
t.Fatalf("merged length: got %d", len(merged.Content))
}
if v, _ := Get(merged, "name"); v != "app" {
t.Errorf("name: got %v", v)
}
if v, _ := Get(merged, "env"); v != "prod" {
t.Errorf("env: got %v", v)
}
if v, _ := Get(merged, "replicas"); v != 5 {
t.Errorf("replicas: got %v", v)
}
if merged.Content[0].Value != "name" || merged.Content[2].Value != "env" || merged.Content[4].Value != "replicas" {
t.Errorf("merge order: %v", merged.Content)
}
}

func TestMergeAddNewKeys(t *testing.T) {
baseData := []byte("a: 1")
ovData := []byte("b: 2\nc: 3")

base, err := LoadConfig(baseData)
if err != nil {
t.Fatalf("LoadConfig base: %v", err)
}
ov, err := LoadConfig(ovData)
if err != nil {
t.Fatalf("LoadConfig overrides: %v", err)
}

merged := Merge(base, ov)
if len(merged.Content) != 6 { // 3 key-value pairs
t.Fatalf("merged length: got %d", len(merged.Content))
}
if merged.Content[0].Value != "a" || merged.Content[2].Value != "b" || merged.Content[4].Value != "c" {
t.Errorf("merge order: %v", merged.Content)
}
}

func TestMapItemPreservesOrder(t *testing.T) {
data := []byte("first: 1\nsecond: 2")
node, err := LoadConfig(data)
if err != nil {
t.Fatal(err)
}
out, err := SaveConfig(node)
if err != nil {
t.Fatal(err)
}
back, err := LoadConfig(out)
if err != nil {
t.Fatal(err)
}
if back.Content[0].Value != "first" || back.Content[2].Value != "second" {
t.Errorf("order changed: %v", back.Content)
}
}
