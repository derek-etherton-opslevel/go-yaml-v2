package main

import (
        "testing"
)

func TestLoadConfig(t *testing.T) {
        data := []byte("a: 1\nb: 2\nc: 3")
        cfg, err := LoadConfig(data)
        if err != nil {
                t.Fatalf("LoadConfig: %v", err)
        }
        if len(cfg.node.Content) != 6 { // 3 key-value pairs = 6 nodes
                t.Errorf("expected 6 nodes (3 pairs), got %d", len(cfg.node.Content))
        }
        if cfg.node.Content[0].Value != "a" || cfg.node.Content[2].Value != "b" || cfg.node.Content[4].Value != "c" {
                t.Errorf("key order not preserved")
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
        if len(roundTrip.node.Content) != 4 { // 2 pairs = 4 nodes
                t.Errorf("round-trip length: got %d nodes", len(roundTrip.node.Content))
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
        base, err := LoadConfig(baseData)
        if err != nil {
                t.Fatalf("LoadConfig base: %v", err)
        }

        ovData := []byte("env: prod\nreplicas: 5")
        ov, err := LoadConfig(ovData)
        if err != nil {
                t.Fatalf("LoadConfig overrides: %v", err)
        }

        merged := Merge(base, ov)
        if len(merged.node.Content) != 6 { // 3 pairs = 6 nodes
                t.Fatalf("merged length: got %d nodes", len(merged.node.Content))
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
        if merged.node.Content[0].Value != "name" || merged.node.Content[2].Value != "env" || merged.node.Content[4].Value != "replicas" {
                t.Errorf("merge order not preserved")
        }
}

func TestMergeAddNewKeys(t *testing.T) {
        baseData := []byte("a: 1")
        base, err := LoadConfig(baseData)
        if err != nil {
                t.Fatalf("LoadConfig base: %v", err)
        }

        ovData := []byte("b: 2\nc: 3")
        ov, err := LoadConfig(ovData)
        if err != nil {
                t.Fatalf("LoadConfig overrides: %v", err)
        }

        merged := Merge(base, ov)
        if len(merged.node.Content) != 6 { // 3 pairs = 6 nodes
                t.Fatalf("merged length: got %d nodes", len(merged.node.Content))
        }
        if merged.node.Content[0].Value != "a" || merged.node.Content[2].Value != "b" || merged.node.Content[4].Value != "c" {
                t.Errorf("merge order not preserved")
        }
}

func TestMapItemPreservesOrder(t *testing.T) {
        data := []byte("first: 1\nsecond: 2")
        cfg, err := LoadConfig(data)
        if err != nil {
                t.Fatal(err)
        }
        out, err := SaveConfig(cfg)
        if err != nil {
                t.Fatal(err)
        }
        back, err := LoadConfig(out)
        if err != nil {
                t.Fatal(err)
        }
        if back.node.Content[0].Value != "first" || back.node.Content[2].Value != "second" {
                t.Errorf("order changed")
        }
}
