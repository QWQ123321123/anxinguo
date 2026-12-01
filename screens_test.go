package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/plugins/videoplayer"
	"github.com/egoist/mygo/ui"
)

// TestScreens writes pictures of the app's pages, for a quick look at
// layout. It runs only when AX_SCREENSHOTS names a directory:
//
//	AX_SCREENSHOTS=/tmp/anxinguo go test -run TestScreens
func TestScreens(t *testing.T) {
	dir := os.Getenv("AX_SCREENSHOTS")
	if dir == "" {
		t.Skip("AX_SCREENSHOTS is not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a := testApp(t)
	a.home = newFeed(nil)
	a.home.started, a.home.more = true, false
	a.home.add(page{cards: sampleCards()})
	saveShot(t, dir, "discover", a.view, nil)

	a.prepareRank()
	a.theaterTab = 0
	saveShot(t, dir, "theater", a.view, func() { a.router.Push("/theater") })

	a.hist.record(watch{SeriesID: "rain", Title: "雨夜之下", Episode: 2, Position: 42,
		Duration: 121, Total: 18, Episodes: map[int]episodeWatch{2: {Position: 42, Duration: 121}}})
	a.hist.record(watch{SeriesID: "s1", Title: "夏日限定心动", Episode: 8, Position: 88,
		Duration: 128, Total: 12, Episodes: map[int]episodeWatch{8: {Position: 88, Duration: 128}}})
	a.favs.add(fav{SeriesID: "s1", Title: "夏日限定心动", Episodes: 12})
	saveShot(t, dir, "mine", a.view, func() { a.router.Push("/mine") })

	saveShot(t, dir, "favorites", a.view, func() {
		a.router.Push("/favorites")
	})

	saveShot(t, dir, "history", a.view, func() { a.router.Push("/history") })

	a.series["s1"] = sampleSeries()
	saveShot(t, dir, "series", a.view, func() { a.router.Push("/series/s1") })

	saveShot(t, dir, "settings", a.view, func() { a.router.Push("/settings") })

	a.query = "测试"
	a.feed("search:测试", func() *feed {
		f := newFeed(nil)
		f.started, f.more = true, false
		f.add(page{cards: sampleCards()})
		return f
	})
	saveShot(t, dir, "search", a.view, func() { a.router.Push("/search?q=测试") })

	a.searches.add("雨夜")
	a.searches.add("古装")
	a.query = ""
	saveShot(t, dir, "search-empty", a.view, func() { a.router.Push("/search") })

	// The player before it has a video: the preparing and failure states.
	a.player = &playerState{
		seriesID: "s1", number: 3, start: 0, gen: 1,
		state: playPreparing, msg: "正在准备", controls: true,
	}
	saveShot(t, dir, "player-preparing", a.playerView, nil)
	a.player.state, a.player.msg = playFailed, "网络连接不稳定，请稍后重试"
	saveShot(t, dir, "player-failed", a.playerView, nil)

	// The controls over a picture, with a stand-in for the video surface.
	a.player.state, a.player.msg = playReady, ""
	a.player.playing, a.player.pos, a.player.dur = true, 45*time.Second, 2*time.Minute
	a.player.videoW, a.player.videoH = 1080, 1920
	a.player.controls, a.player.controlsAt = true, time.Now()
	a.player.rate = 1
	a.player.epID = "e3"
	a.danmakuOn = true
	a.danmaku["e3"] = &danmakuTrack{lines: []bullet{
		{at: 40000, text: "这段太好笑了", lane: 0, width: 150},
		{at: 41000, text: "男主终于开窍了", lane: 1, width: 160},
		{at: 42000, text: "+1", lane: 2, width: 30},
	}}
	a.player.player = &videoplayer.Player{} // only to let the overlay draw
	saveShot(t, dir, "player-controls", func(c *ui.Context) {
		dark := *ui.DarkTheme()
		dark.Accent = cAccent
		ui.Themed(c, &dark).Fill().Background(ui.RGB(0, 0, 0)).Children(func() {
			ui.Box(c).Fill().Background(ui.Hex("#1B2A24"))
			ui.Box(c).Absolute().Fill().PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
				a.drawDanmaku(p, r, a.player)
			})
			a.playerControls(c, a.player)
		})
	}, nil)
	a.player = nil

	// The player as a page of the main window, without the bottom bar.
	a.series["s1"] = sampleSeries()
	a.player = &playerState{
		seriesID: "s1", number: 3, start: 0, gen: 1,
		state: playFailed, msg: "网络连接不稳定，请稍后重试", controls: true, rate: 1,
	}
	saveShot(t, dir, "player-route", a.view, func() { a.router.Push("/play/s1") })
	a.player = nil
}

func saveShot(t *testing.T, dir, name string, view func(*ui.Context), setup func()) {
	t.Helper()
	tt := ui.NewTester(view, 420, 900)
	if setup != nil {
		setup()
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	img := tt.Image()
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func sampleCards() []card {
	titles := []string{"夏日限定心动", "夜色里的她", "重生之我在古代开饭馆", "闪婚后被大佬宠上天",
		"离婚后前夫哭着求复合", "穿越成反派的小娇妻", "首席的心尖宠", "山海有归期"}
	var out []card
	for i, s := range titles {
		out = append(out, card{ID: fmt.Sprintf("s%d", i+1), Title: s,
			Sub: fmt.Sprintf("%d 集", 60+i*10), Rank: i + 1})
	}
	return out
}

func sampleSeries() *seriesPage {
	s := &model.Series{
		SeriesSummary: model.SeriesSummary{
			ID: "s1", Title: "夏日限定心动", EpisodeCount: 12,
			Description: "一场始于海边的误会，让两个原本不会相遇的人住进了同一间民宿。",
		},
		Heat: 12345678,
	}
	sp := &seriesPage{id: "s1", series: s}
	for i := 1; i <= 12; i++ {
		sp.episodes = append(sp.episodes, model.Episode{
			ID: fmt.Sprintf("e%d", i), SeriesID: "s1", Number: i, Playable: i != 7,
		})
	}
	return sp
}

func (a *app) prepareRank() {
	f := a.feed("rank::", func() *feed {
		f := newFeed(nil)
		f.started, f.more = true, false
		f.add(page{cards: sampleCards()})
		return f
	})
	f.started, f.more = true, false
}

func (a *app) prepareNew() {
	a.feed("new:", func() *feed {
		f := newFeed(nil)
		f.started, f.more = true, false
		f.add(page{cards: sampleCards()})
		return f
	})
}

func (a *app) prepareHot() {
	if a.hot != nil {
		return
	}
	var items []model.HotItem
	for i, s := range sampleCards() {
		items = append(items, model.HotItem{Position: i + 1, SeriesID: s.ID, Title: s.Title,
			EpisodeCount: s.Episodes, SearchScore: fmt.Sprintf("%d万热搜值", 355-i*20)})
	}
	a.hot = &model.HotSearch{
		Guesses: []model.HotItem{{SeriesID: "s1", Title: "夏日限定心动"}},
		Boards:  []model.HotBoard{{Name: "短剧热搜榜", Items: items}},
	}
}
