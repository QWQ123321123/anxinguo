package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreWritesTheLatestSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.json")
	s, list := openStore[int](path)
	if len(list) != 0 {
		t.Fatalf("new store reads %v", list)
	}
	s.put([]int{1, 2})
	s.put([]int{3})
	s.flush()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != 3 {
		t.Fatalf("wrote %v", got)
	}
}

func TestStoreReadsAndReplaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.json")
	_ = os.WriteFile(path, []byte(`[{"id":"a","title":"one"}]`), 0o644)
	s, list := openStore[blockedSeries](path)
	if len(list) != 1 || list[0].ID != "a" {
		t.Fatalf("read %+v", list)
	}
	s.put([]blockedSeries{{ID: "b"}})
	s.flush()
	s2, list2 := openStore[blockedSeries](path)
	if len(list2) != 1 || list2[0].ID != "b" {
		t.Fatalf("reopened %+v", list2)
	}
	_ = s2
}

func TestStoreSurvivesAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	_, list := openStore[int](path)
	if list != nil {
		t.Fatalf("missing file reads %v", list)
	}
}
