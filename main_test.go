package main

import (
	"path/filepath"
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/ui"
)

// testApp is an app on a temporary directory, with no network: feeds are
// filled before a test renders the view.
func testApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	a := newApp(dir, filepath.Join(dir, "cache"))
	close(a.ready)
	a.update = func(fn func()) { fn() }
	a.covers = newCovers(filepath.Join(dir, "cache", "covers"), a.update)
	// No network: the home feed has one card and asks for no more.
	a.home = newFeed(nil)
	a.home.started, a.home.more = true, false
	a.home.add(page{cards: []card{{ID: "test", Title: "测试短剧"}}})
	t.Cleanup(func() {
		a.hist.store.flush()
		a.favs.store.flush()
		a.blocked.store.flush()
		a.searches.store.flush()
	})
	return a
}

// The view runs without a window in tests, which click and type as a user
// would.
func TestDiscoverView(t *testing.T) {
	a := testApp(t)
	a.home = newFeed(nil)
	a.home.started, a.home.more = true, false
	a.home.add(page{cards: []card{{ID: "1", Title: "测试短剧", Sub: "80 集"}}})
	tt := ui.NewTester(a.view, 420, 860)
	if !tt.HasText("安心果") {
		t.Fatalf("no title: %q", tt.Texts())
	}
	if !tt.HasText("测试短剧") {
		t.Fatalf("no card: %q", tt.Texts())
	}
}

// The bottom bar changes the tab and the page it shows.
func TestTabs(t *testing.T) {
	a := testApp(t)
	a.home = newFeed(nil)
	a.home.started, a.home.more = true, false
	a.home.add(page{cards: []card{{ID: "1", Title: "测试短剧"}}})
	tt := ui.NewTester(a.view, 420, 860)
	if err := tt.Click("我的"); err != nil {
		t.Fatal(err)
	}
	if got := a.router.Path(); got != "/mine" {
		t.Fatalf("path %q after tapping 我的", got)
	}
	if !tt.HasText("无广告 · 不烧心") {
		t.Fatalf("no 我的 page: %q", tt.Texts())
	}
}

// Saving a series shows it in 收藏 without asking the server.
func TestFavoritesPage(t *testing.T) {
	a := testApp(t)
	a.favs.add(fav{SeriesID: "s1", Title: "收藏的剧", Episodes: 12})
	a.router.Push("/favorites")
	tt := ui.NewTester(a.view, 420, 860)
	if !tt.HasText("收藏的剧") {
		t.Fatalf("no favorite: %q", tt.Texts())
	}
}

// Leaving the player page lets go of its video and gives the bar back.
func TestPlayerRouteLeaves(t *testing.T) {
	a := testApp(t)
	a.series["s1"] = &seriesPage{
		id:     "s1",
		series: &model.Series{SeriesSummary: model.SeriesSummary{ID: "s1", Title: "测试短剧"}},
		episodes: []model.Episode{
			{ID: "e1", SeriesID: "s1", Number: 1, Playable: true},
		},
	}
	a.player = &playerState{seriesID: "s1", number: 1, state: playFailed, msg: "失败", controls: true, rate: 1}
	a.router.Push("/play/s1")
	tt := ui.NewTester(a.view, 420, 900)
	tt.Frame()
	if !a.onPlayer {
		t.Fatal("not on the player after its route")
	}
	a.leavePlayer()
	tt.Frame()
	if a.onPlayer {
		t.Fatal("still on the player after leaving")
	}
	if a.player != nil {
		t.Fatal("player state kept after leaving")
	}
	if got := a.router.Path(); got != "/discover" {
		t.Fatalf("path %q after leaving the player", got)
	}
}
