package main

import (
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func TestFeedDedupesAndStops(t *testing.T) {
	f := newFeed(nil)
	f.add(page{cards: []card{{ID: "a"}, {ID: "a"}, {ID: "b"}}, cursor: "c1", more: true})
	if len(f.cards) != 2 || f.cards[0].ID != "a" || f.cards[1].ID != "b" {
		t.Fatalf("cards %+v", f.cards)
	}
	// A page with nothing new, though it says more, ends the feed: the
	// server would otherwise hand out the same rows forever.
	f.add(page{cards: []card{{ID: "a"}}, cursor: "c2", more: true})
	if f.more {
		t.Fatal("more after a page with nothing new")
	}
}

func TestFeedStaleKeepsTheCache(t *testing.T) {
	f := newFeed(nil)
	f.add(page{cards: []card{{ID: "old"}}, cursor: "c0"})
	f.stale = true
	f.add(page{cards: []card{{ID: "new"}}, cursor: "c1", more: true})
	if len(f.cards) != 2 || f.cards[0].ID != "new" || f.cards[1].ID != "old" {
		t.Fatalf("cards %+v, stale %v", f.cards, f.stale)
	}
}

func TestNumberSeasons(t *testing.T) {
	got := numberSeasons([]model.Season{
		{SeriesID: "b", Title: "浅浅归聿第二季"},
		{SeriesID: "a", Title: "浅浅归聿"},
		{SeriesID: "c", Title: "浅浅归聿第三季"},
	})
	if len(got) != 3 || got[0].SeriesID != "a" || got[1].SeriesID != "b" || got[2].SeriesID != "c" {
		t.Fatalf("seasons %+v", got)
	}
	for i, s := range got {
		if s.Index != i+1 {
			t.Fatalf("season %d has index %d", i, s.Index)
		}
	}
}

func TestChineseNumber(t *testing.T) {
	for in, want := range map[string]int{
		"3": 3, "三": 3, "十": 10, "十一": 11, "二十三": 23, "一百零二": 102,
	} {
		if got := chineseNumber(in); got != want {
			t.Errorf("chineseNumber(%q) = %d, want %d", in, got, want)
		}
	}
}
