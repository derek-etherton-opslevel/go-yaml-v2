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
        mapping := cfg
        if cfg.Kind == yaml.DocumentNode && len(cfg.Content) > 0 {
                mapping = cfg.Content[0]
        }
        // Each key-value pair takes 2 nodes, so 3 pairs = 6 nodes
        if len(mapping.Content) != 6 {
                t.Errorf("expected 6 content nodes (3 pairs), got %d", len(mapping.Content))
        }
        if mapping.Content[0].Value != "a" || mapping.Content[2].Value != "b" || mapping.Content[4].Value != "c" {
                t.Errorf("key order not preserved")
        }
}

func TestSaveConfig(t *testing.T) {
        cfg := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "name"},
                                        {Kind: yaml.ScalarNode, Value: "test"},
                                        {Kind: yaml.ScalarNode, Value: "version"},
                                        {Kind: yaml.ScalarNode, Value: "2.0"},
                                },
                        },
                },
        }
        out, err := SaveConfig(cfg)
        if err != nil {
                t.Fatalf("SaveConfig: %v", err)
        }
        roundTrip, err := LoadConfig(out)
        if err != nil {
                t.Fatalf("LoadConfig round-trip: %v", err)
        }
        mapping := roundTrip
        if roundTrip.Kind == yaml.DocumentNode && len(roundTrip.Content) > 0 {
                mapping = roundTrip.Content[0]
        }
        if len(mapping.Content) != 4 {
                t.Errorf("round-trip length: got %d content nodes (expected 4)", len(mapping.Content))
        }
}

func TestGet(t *testing.T) {
        cfg := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "name"},
                                        {Kind: yaml.ScalarNode, Value: "myapp"},
                                        {Kind: yaml.ScalarNode, Value: "count"},
                                        {Kind: yaml.ScalarNode, Value: "42", Tag: "!!int"},
                                },
                        },
                },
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
        base := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "name"},
                                        {Kind: yaml.ScalarNode, Value: "app"},
                                        {Kind: yaml.ScalarNode, Value: "env"},
                                        {Kind: yaml.ScalarNode, Value: "dev"},
                                        {Kind: yaml.ScalarNode, Value: "replicas"},
                                        {Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},
                                },
                        },
                },
        }
        ov := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "env"},
                                        {Kind: yaml.ScalarNode, Value: "prod"},
                                        {Kind: yaml.ScalarNode, Value: "replicas"},
                                        {Kind: yaml.ScalarNode, Value: "5", Tag: "!!int"},
                                },
                        },
                },
        }
        merged := Merge(base, ov)
        mapping := merged
        if merged.Kind == yaml.DocumentNode && len(merged.Content) > 0 {
                mapping = merged.Content[0]
        }
        if len(mapping.Content) != 6 {
                t.Fatalf("merged length: got %d content nodes (expected 6)", len(mapping.Content))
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
        if mapping.Content[0].Value != "name" || mapping.Content[2].Value != "env" || mapping.Content[4].Value != "replicas" {
                t.Errorf("merge order not preserved")
        }
}

func TestMergeAddNewKeys(t *testing.T) {
        base := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "a"},
                                        {Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},
                                },
                        },
                },
        }
        ov := &yaml.Node{
                Kind: yaml.DocumentNode,
                Content: []*yaml.Node{
                        {
                                Kind: yaml.MappingNode,
                                Content: []*yaml.Node{
                                        {Kind: yaml.ScalarNode, Value: "b"},
                                        {Kind: yaml.ScalarNode, Value: "2", Tag: "!!int"},
                                        {Kind: yaml.ScalarNode, Value: "c"},
                                        {Kind: yaml.ScalarNode, Value: "3", Tag: "!!int"},
                                },
                        },
                },
        }
        merged := Merge(base, ov)
        mapping := merged
        if merged.Kind == yaml.DocumentNode && len(merged.Content) > 0 {
                mapping = merged.Content[0]
        }
        if len(mapping.Content) != 6 {
                t.Fatalf("merged length: got %d content nodes (expected 6)", len(mapping.Content))
        }
        if mapping.Content[0].Value != "a" || mapping.Content[2].Value != "b" || mapping.Content[4].Value != "c" {
                t.Errorf("merge order not preserved")
        }
}

func TestMapItemPreservesOrder(t *testing.T) {
        node := &yaml.Node{
                Kind: yaml.MappingNode,
                Content: []*yaml.Node{
                        {Kind: yaml.ScalarNode, Value: "first"},
                        {Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},
                        {Kind: yaml.ScalarNode, Value: "second"},
                        {Kind: yaml.ScalarNode, Value: "2", Tag: "!!int"},
                },
        }
        out, err := yaml.Marshal(node)
        if err != nil {
                t.Fatal(err)
        }
        back, err := LoadConfig(out)
        if err != nil {
                t.Fatal(err)
        }
        mapping := back
        if back.Kind == yaml.DocumentNode && len(back.Content) > 0 {
                mapping = back.Content[0]
        }
        if mapping.Content[0].Value != "first" || mapping.Content[2].Value != "second" {
                t.Errorf("order changed")
        }
}
