package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSearchHistoryKeepsLatestUnique(t *testing.T) {
	h := loadSearchHistory(t.TempDir())
	t.Cleanup(h.store.flush)
	for i := 0; i < 12; i++ {
		h.add(fmt.Sprintf("关键词 %d", i))
	}
	h.add("  关键词   5 ")
	if len(h.list) != searchHistoryLimit {
		t.Fatalf("kept %d searches, want %d", len(h.list), searchHistoryLimit)
	}
	if h.list[0] != "关键词 5" {
		t.Fatalf("latest search is %q, want 关键词 5", h.list[0])
	}
	h.add("Drama")
	h.add("drama")
	if h.list[0] != "drama" {
		t.Fatalf("latest search is %q, want drama", h.list[0])
	}
	seen := map[string]bool{}
	for _, q := range h.list {
		if seen[q] {
			t.Fatalf("duplicate search %q in %q", q, h.list)
		}
		seen[q] = true
	}
	h.clear()
	if len(h.list) != 0 {
		t.Fatalf("clear left %d searches", len(h.list))
	}
}

func TestSearchHistoryPersists(t *testing.T) {
	dir := t.TempDir()
	h := loadSearchHistory(dir)
	h.add("雨夜")
	h.add("古装")
	h.store.flush()

	again := loadSearchHistory(dir)
	if len(again.list) != 2 || again.list[0] != "古装" || again.list[1] != "雨夜" {
		t.Fatalf("reloaded history %q", again.list)
	}
	again.clear()
	again.store.flush()

	empty := loadSearchHistory(dir)
	if len(empty.list) != 0 {
		t.Fatalf("cleared history reloaded as %q", empty.list)
	}
}

func TestSearchHistoryPage(t *testing.T) {
	a := testApp(t)
	a.searches.add("雨夜")
	a.searches.add("古装")
	a.query = ""
	a.router.Push("/search")
	tt := ui.NewTester(a.view, 420, 860)
	tt.Frame()
	if !tt.HasText("搜索历史") {
		t.Fatalf("no search history heading: %q", tt.Texts())
	}
	if !tt.HasText("古装") {
		t.Fatalf("no history chip: %q", tt.Texts())
	}
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.searches.list) != 0 {
		t.Fatalf("clear left %q", a.searches.list)
	}
	if tt.HasText("搜索历史") {
		t.Fatalf("search history still shown: %q", tt.Texts())
	}
}

func TestSearchHistoryChipSearches(t *testing.T) {
	a := testApp(t)
	a.searches.add("雨夜")
	a.query = ""
	f := newFeed(nil)
	f.started, f.more = true, false
	a.feeds["search:雨夜"] = f
	a.router.Push("/search")
	tt := ui.NewTester(a.view, 420, 860)
	tt.Frame()
	if err := tt.Click("雨夜"); err != nil {
		t.Fatal(err)
	}
	if a.query != "雨夜" {
		t.Fatalf("query %q after tapping history", a.query)
	}
	if got := a.router.Query("q"); got != "雨夜" {
		t.Fatalf("q %q after tapping history", got)
	}
}
