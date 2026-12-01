// 安心果 is a calm, ad-free Android client for Hongguo short dramas, built
// with MyGo's native UI and the openhongguo SDK.
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"anxinguo/internal/playerchrome"
)

// app is the state the window shows. Everything in it belongs to the main
// thread: work on other goroutines hands its results over with update.
type app struct {
	win    *mygo.Window
	ready  chan struct{} // closed once win is set
	update func(func())  // queues a change and redraws on the main thread
	router *ui.Router

	client   *client
	covers   *covers
	hist     *history
	favs     *favorites
	blocked  *blocklist
	searches *searchHistory
	updater  *updaterState
	chrome   playerchrome.Window
	windowBg string
	barStyle mygo.BarStyle

	dataDir  string
	cacheDir string

	// The shell: which tab, and the section its pages belong to.
	tab     int // 0 首页, 1 剧场, 2 我的
	section string

	// 剧场: which board shows.
	theaterTab  int // 0 热播榜, 1 新剧, 2 热搜
	theaterList ui.ListState

	// 我的: which list and status show.
	mineTab    int    // 0 历史, 1 收藏, 2 已看完
	mineFilter string // all, finished, watching

	// 发现: 推荐, 排行榜, 新剧上线, 热搜.
	discoverTab  int
	home         *feed
	homeList     ui.ListState
	feeds        map[string]*feed
	rankContent  string
	rankBoard    string
	rankIdx      int
	rankContents []model.RankContent
	newDate      string
	newDates     []string
	hot          *model.HotSearch
	hotLoading   bool
	hotErr       error

	// 搜索.
	query       string
	routeQuery  string // the q the page came with, to fill the field once
	searchField ui.Handle

	// 我的: 收藏 and 最近播放.
	favFeed      *feed
	historyList  ui.ListState
	favRev       int
	recentFilter string

	// Series and playback.
	series   map[string]*seriesPage
	futures  map[string]*future
	prepares map[string]*prepareJob
	sources  map[string]preparedSource
	proxy    *proxy
	player   *playerState
	onPlayer bool
	gen      int

	// 弹幕: whether they show, the episodes' lines read so far, and how
	// to read more (the client's ListDanmaku; tests swap it).
	danmakuOn    bool
	danmaku      map[string]*danmakuTrack
	danmakuOrder []string
	listDanmaku  func(ctx context.Context, seriesID, episodeID string, opts sdk.DanmakuOptions) (*model.DanmakuPage, error)

	// Settings.
	settings settingsState
}

func newApp(dataDir, cacheDir string) *app {
	_ = os.MkdirAll(dataDir, 0o755)
	_ = os.MkdirAll(cacheDir, 0o755)
	// 0.1.2 and earlier kept whole decrypted episodes here. The player now
	// streams through the local proxy, so let the old files go.
	go func() { _ = os.RemoveAll(filepath.Join(cacheDir, "episodes")) }()
	a := &app{
		ready:      make(chan struct{}),
		router:     ui.NewRouter("/discover"),
		dataDir:    dataDir,
		cacheDir:   cacheDir,
		section:    "/discover",
		mineFilter: "all",
		feeds:      map[string]*feed{},
		series:     map[string]*seriesPage{},
		futures:    map[string]*future{},
		prepares:   map[string]*prepareJob{},
		sources:    map[string]preparedSource{},
		danmaku:    map[string]*danmakuTrack{},
		danmakuOn:  danmakuOn(dataDir),
		hist:       loadHistory(dataDir),
		favs:       loadFavorites(dataDir),
		blocked:    loadBlocked(dataDir),
		searches:   loadSearchHistory(dataDir),
		updater:    loadUpdater(dataDir),
	}
	// Pages settle with a short, quiet spring rather than a fixed curve,
	// so moving between them does not stop dead.
	pageMotion := ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.06}}
	a.router.Animation = &pageMotion
	a.update = func(fn func()) {
		<-a.ready
		a.win.Update(fn)
	}
	a.covers = newCovers(filepath.Join(cacheDir, "covers"), a.update)
	a.home = newFeed(a.discover)
	// Last launch's recommendations show at once; fresh ones replace them.
	if cards := a.loadHomeCache(); len(cards) > 0 {
		a.home.add(page{cards: cards, more: true})
		a.home.stale = true
	}
	a.home.onPage = func(page) { a.saveHomeCache(a.home.cards) }
	return a
}

func main() {
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	cacheDir, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(dataDir, cacheDir)
	if a.proxy, err = newProxy(); err != nil {
		log.Fatal(err)
	}
	if a.client, err = newClient(dataDir); err != nil {
		log.Fatal(err)
	}
	if s := loadSignerSettings(dataDir); s.URL != "" {
		if err := a.client.setSigner(s.URL, s.Token); err != nil {
			log.Printf("signer: %v", err)
		}
	}
	a.listDanmaku = a.client.ListDanmaku
	// What was saved last, as the app closed, reaches the disk.
	mygo.App.OnQuit(func() {
		a.hist.store.flush()
		a.favs.store.flush()
		a.blocked.store.flush()
		a.searches.store.flush()
	})
	// A phone that goes to the background pauses the picture, as the
	// system's own players do; the next state report redraws the controls.
	mygo.Power.OnSuspend(func() {
		if st := a.player; st != nil && st.player != nil {
			st.player.Pause()
		}
	})
	// The system shows its bars again on resume; the player hides them.
	mygo.Power.OnResume(func() {
		if a.player != nil {
			mygo.SystemBars.SetHidden(true)
			a.setPlayerChrome(true)
		}
		a.update(func() { a.maybeCheckUpdates() })
	})
	// The system is short of memory: keep only what the frames show.
	mygo.App.OnMemoryWarning(func() { a.covers.clearMemory() })
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           "安心果",
			Width:           420,
			Height:          860,
			MinWidth:        360,
			MinHeight:       600,
			StateKey:        "main",
			BackgroundColor: "#F5EFE4",
			Content:         ui.View(a.view),
		})
		// The Android window around the player; other platforms have
		// none, and the player still works there.
		if a.chrome, err = playerchrome.NewWindow(); err != nil {
			a.chrome = nil
		}
		if a.chrome != nil && a.onPlayer {
			a.setPlayerChrome(true)
		}
		close(a.ready)
		// Short dramas are vertical: keep the app upright, as a phone app
		// of its kind does.
		mygo.SetOrientations(mygo.OrientationPortrait)
		a.loadMore(a.home)
		a.startUpdateChecks()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
