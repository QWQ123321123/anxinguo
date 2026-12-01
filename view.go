package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

const (
	gridPad = float32(16)
	gridGap = float32(10)
)

// view is the window's shell: the page the router shows, and the bar of
// destinations under it.
func (a *app) view(c *ui.Context) {
	path := a.router.Path()
	onPlayer := strings.HasPrefix(path, "/play/")
	onSeries := strings.HasPrefix(path, "/series/")
	onTheater := path == "/theater"
	mainTab := path == "/discover" || onTheater || path == "/mine"
	if a.onPlayer && !onPlayer {
		// Left the player: let go of the video, and give the bars and the
		// upright screen back.
		a.closePlayerState()
		a.setPlayerChrome(false)
		mygo.SystemBars.SetHidden(false)
		mygo.SetOrientations(mygo.OrientationPortrait)
	}
	if !a.onPlayer && onPlayer {
		mygo.SystemBars.SetHidden(true)
		a.setPlayerChrome(true)
		// The player may turn with the phone; the rotate button forces it.
		mygo.SetOrientations(mygo.OrientationAny)
	}
	a.onPlayer = onPlayer
	a.syncSection(path)

	darkPage := onPlayer || onSeries || onTheater
	switch {
	case onPlayer:
		a.setWindowBackground("#000000")
		a.setBarStyle(mygo.BarStyleLight)
	case darkPage:
		a.setWindowBackground("#0B0D0C")
		a.setBarStyle(mygo.BarStyleLight)
	default:
		a.setWindowBackground("#F5EFE4")
		a.setBarStyle(mygo.BarStyleDark)
	}

	// The paper pages keep their light editorial identity; 剧场, a series
	// and the player are the dark chapters.
	theme := appTheme(false)
	bg := theme.Background
	switch {
	case onPlayer:
		bg = ui.RGB(0, 0, 0)
	case darkPage:
		bg = cNight
	}

	ui.Themed(c, theme).Fill().Background(bg).Children(func() {
		ui.Box(c).Fill().Children(func() {
			a.router.View(c, func(r *ui.Route) {
				switch {
				case r.Match("/discover"):
					a.homePage(c)
				case r.Match("/theater"):
					a.theaterPage(c)
				case r.Match("/search"):
					a.searchPageNew(c, r.Query("q"))
				case r.Match("/series/{id}"):
					a.seriesView(c, r.Param("id"))
				case r.Match("/play/{id}"):
					a.playerPage(c, r.Param("id"))
				case r.Match("/mine"):
					a.minePageNew(c)
				case r.Match("/favorites"):
					a.favoritesPage(c)
				case r.Match("/history"):
					a.historyPage(c)
				case r.Match("/settings"):
					a.settingsPage(c)
				case r.Match("/blocked"):
					a.blockedPage(c)
				default:
					a.homePage(c)
				}
			}).Fill()
			if onTheater || onSeries {
				a.stageSafeEdges(c)
			}
			if mainTab {
				a.dockScrim(c, onTheater)
				a.dock(c)
			}
			if !onPlayer {
				a.updateModal(c)
			}
		})
	})
}

// setWindowBackground colors the window behind the page, including the
// edges around the system's bars.
func (a *app) setWindowBackground(color string) {
	if a.win == nil || a.windowBg == color {
		return
	}
	a.windowBg = color
	_ = a.win.SetBackgroundColor(color)
}

// setPlayerChrome paints the Android window black behind the player,
// cutout and all, and lets the picture draw into the cutout. Other platforms
// have no such window.
func (a *app) setPlayerChrome(on bool) {
	if a.chrome == nil {
		return
	}
	if on {
		_ = a.chrome.Enter()
	} else {
		_ = a.chrome.Leave()
	}
}

// setBarStyle picks light or dark status bar icons for the page under them.
func (a *app) setBarStyle(style mygo.BarStyle) {
	if a.barStyle == style {
		return
	}
	a.barStyle = style
	mygo.SystemBars.SetStyle(style)
}

// syncSection remembers which tab a page belongs to, so a series opened
// from 搜索 keeps 搜索 chosen when it comes back.
func (a *app) syncSection(path string) {
	switch {
	case path == "/discover":
		a.tab, a.section = 0, path
	case path == "/theater":
		a.tab, a.section = 1, path
	case path == "/favorites", path == "/history", path == "/settings", path == "/blocked", path == "/mine":
		a.tab, a.section = 2, path
	case path == "/search":
		// Search opens over the tab it came from: keep that tab chosen.
		a.section = path
	case strings.HasPrefix(path, "/series/"), strings.HasPrefix(path, "/play/"):
		// keep the tab the viewer came from
	default:
		a.section = path
	}
}

// stageSafeEdges paints the window's inset strips in the dark pages, as
// the player does in black: the page background stops at the safe area,
// and a light navigation bar would otherwise show a white band under 剧场
// and a series.
func (a *app) stageSafeEdges(c *ui.Context) {
	top, right, bottom, left := c.SafeArea()
	if top <= 0 && right <= 0 && bottom <= 0 && left <= 0 {
		return
	}
	ui.Overlay(c, func() {
		if top > 0 {
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(top).Background(cNight)
		}
		if bottom > 0 {
			ui.Box(c).Absolute().Bottom(0).Left(0).Right(0).Height(bottom).Background(cNight)
		}
		if left > 0 {
			ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(left).Background(cNight)
		}
		if right > 0 {
			ui.Box(c).Absolute().Right(0).Top(0).Bottom(0).Width(right).Background(cNight)
		}
	})
}

// dockScrim fades the last rows under the floating dock instead of
// letting covers run into it and the navigation bar.
func (a *app) dockScrim(c *ui.Context, dark bool) {
	from, to := ui.RGBA(245, 239, 228, 0), cPaper
	if dark {
		from, to = ui.RGBA(11, 13, 12, 0), cNight
	}
	ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(104).PassThrough().
		LinearGradient(ui.LinearGradient{From: from, To: to, Angle: 180})
}

// topBar is a page's bar: a title, a way back, and what goes at the end.
func (a *app) topBar(c *ui.Context, title string, back bool, trailing func()) {
	opts := mobile.TopBarOptions{Title: title, Trailing: trailing}
	if back {
		opts.Leading = func() { ui.BackButton(c, a.router) }
	}
	mobile.TopBar(c, opts)
}

// iconButton is a round button that draws an icon.
func (a *app) iconButton(c *ui.Context, key, label string, draw func(*ui.Painter, ui.Rect, ui.Color)) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(key)).Size(40, 40).Radius(20).Center().Label(label).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Box(c).Size(22, 22).Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, t.Text) })
	})
	return b
}

// chip is a capsule that chooses one of a few, as a chart or a day.
func (a *app) chip(c *ui.Context, key, label string, on bool) bool {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(key)).Padding(6, 12).Radius(999).Label(label).Cursor(ui.CursorPointer)
	switch {
	case on:
		b.Background(t.Text).TextColor(t.Background)
	case b.Hovered():
		b.Background(t.Text.Alpha(0.14))
	default:
		b.Background(t.Text.Alpha(0.07))
	}
	b.Children(func() { ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine() })
	return b.Clicked() && !on
}

// --- 发现 ---

func (a *app) discoverPage(c *ui.Context) {
	a.topBar(c, "安心果", false, func() {
		if a.iconButton(c, "settings", "设置", iconSettings).Clicked() {
			a.router.Push("/settings")
		}
	})
	ui.Row(c).Padding(4, gridPad, 10, gridPad).Children(func() {
		ui.Segmented(c.Key("discover-tabs"), &a.discoverTab, "推荐", "排行", "新剧", "热搜").FillWidth()
	})
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		switch a.discoverTab {
		case 0:
			a.cardGrid(c, a.home, "暂时没有推荐")
		case 1:
			a.rankBody(c)
		case 2:
			a.newBody(c)
		case 3:
			a.hotBody(c, "热搜")
		}
	})
}

// cardGrid is a grid of posters that asks for the next page as it nears
// its end.
func (a *app) cardGrid(c *ui.Context, f *feed, empty string) {
	a.cardGridMode(c, f, empty, true)
}

// cardGridMode is cardGrid, with or without the blocked series hidden:
// 收藏 keeps a series the viewer blocked but saved.
func (a *app) cardGridMode(c *ui.Context, f *feed, empty string, hideBlocked bool) {
	cards := f.cards
	if hideBlocked {
		cards = f.visibleCards(a.blocked)
	}
	if len(cards) == 0 {
		a.feedState(c, f, empty)
		return
	}
	w, _ := c.Size()
	cols := 2
	if w >= 700 {
		cols = 3
	}
	if w >= 1000 {
		cols = 4
	}
	cellW := (w - 2*18 - float32(cols-1)*13) / float32(cols)
	rowH := cellW*4/3 + 58
	ui.GridView(c, &f.grid, len(cards), cellW, rowH, func(i int) {
		a.seriesTile(c, cards[i], cellW)
		if i >= len(cards)-cols*2 && f.more {
			a.loadMore(f)
		}
	}).Fill().Padding(8, 18, 110, 18)
}

// cardCell is a series in a grid: its poster, title and a line about it.
func (a *app) cardCell(c *ui.Context, k card) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(k.ID)).Fill().Label(k.Title).Cursor(ui.CursorPointer)
	saved := a.favs.has(k.ID)
	b.ContextMenu(func(m *ui.Menu) {
		if m.Item(favLabel(saved)).Chosen() {
			a.favs.toggle(favOf(k))
		}
		if m.Item("屏蔽这部剧").Chosen() {
			a.blocked.add(k)
		}
	})
	b.Children(func() {
		ui.Column(c).Fill().Gap(6).Padding(2, 2, 4, 2).Children(func() {
			poster := a.poster(c, k.Cover, 10).Grow(1).Basis(0).MinHeight(0)
			poster.Children(func() {
				if k.Rank > 0 {
					ui.Textf(c, "%d", k.Rank).FontSize(11).FontWeight(700).TextColor(ui.RGB(255, 255, 255)).
						Padding(2, 6).Radius(8).Background(ui.RGBA(0, 0, 0, 0.55)).Absolute().Top(6).Left(6)
				}
				if w, ok := a.hist.get(k.ID); ok {
					if _, frac := w.episodeState(w.Episode); frac > 0 && frac < 1 {
						ui.Progress(c, frac).Absolute().Left(0).Right(0).Bottom(0).Height(3).Label("观看进度")
					}
				}
			})
			ui.Text(c, k.Title).FontSize(13).FontWeight(500).SingleLine()
			if k.Sub != "" {
				ui.Text(c, k.Sub).FontSize(11).TextColor(t.TextMuted).SingleLine()
			}
		})
	})
	if b.Clicked() {
		a.router.Push("/series/" + k.ID)
	}
}

// poster is a cover in a rounded frame, a quiet mark until it loads.
func (a *app) poster(c *ui.Context, cover string, radius float32) ui.Element {
	t := c.Theme()
	b := ui.Box(c).Radius(radius).Clip().Background(t.Text.Alpha(0.06))
	b.Children(func() {
		if bmp, alpha := a.covers.get(c, cover); bmp != nil {
			ui.Image(c, bmp).Fill().Fit(ui.Cover).Opacity(alpha)
		} else {
			ui.Box(c).Fill().Center().Children(func() {
				ui.Box(c).Size(30, 30).Draw(func(p *ui.Painter, r ui.Rect) {
					iconFlame(p, r, t.Text.Alpha(0.16))
				})
			})
		}
	})
	return b
}

// feedState is what a feed with no series yet shows.
func (a *app) feedState(c *ui.Context, f *feed, empty string) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(24).Center().Gap(10).Children(func() {
		switch {
		case f.err != nil && f.tries < 4:
			// Try again by itself, after 2, 4, 8 and 16 seconds.
			wait := time.Duration(2<<f.tries) * time.Second
			if since := time.Since(f.errAt); since >= wait {
				f.tries++
				a.retry(f)
			} else {
				c.After(wait - since)
			}
			ui.Spinner(c).FontSize(20).Label("正在重试")
			ui.Text(c, "网络不稳定，正在重试…").FontSize(13).TextColor(t.TextMuted)
		case f.err != nil:
			ui.Text(c, "加载失败").FontSize(15).FontWeight(600)
			ui.Text(c, friendly(f.err)).FontSize(13).TextColor(t.TextMuted).TextAlign(ui.Center).MaxWidth(300)
			if ui.Button(c.Key("retry"), "重试").Clicked() {
				f.tries = 0
				a.retry(f)
			}
		case f.loading || !f.started || (f.more && len(f.cards) > 0):
			ui.Spinner(c).FontSize(20).Label("正在加载")
			a.loadMore(f)
		default:
			ui.Text(c, empty).FontSize(14).TextColor(t.TextMuted).TextAlign(ui.Center)
		}
	})
}

// listFeed is a vertical list of series, as charts and the calendar show
// them.
func (a *app) listFeed(c *ui.Context, f *feed, empty string) {
	cards := f.visibleCards(a.blocked)
	if len(cards) == 0 {
		a.feedState(c, f, empty)
		return
	}
	f.list.Key = func(i int) any { return cards[i].ID }
	ui.List(c, &f.list, len(cards), func(i int) {
		a.listCard(c, cards[i])
		if i >= len(cards)-4 && f.more {
			a.loadMore(f)
		}
		ui.Divider(c).Background(c.Theme().Border)
	}).Fill().Padding(4, gridPad, 110, gridPad)
}

func (a *app) listCard(c *ui.Context, k card) {
	t := c.Theme()
	saved := a.favs.has(k.ID)
	row := ui.ButtonBase(c.Key(k.ID)).FillWidth().Height(82).Padding(8, 2, 8, 2).
		Label(k.Title).Cursor(ui.CursorPointer)
	row.ContextMenu(func(m *ui.Menu) {
		if m.Item(favLabel(saved)).Chosen() {
			a.favs.toggle(favOf(k))
		}
		if m.Item("屏蔽这部剧").Chosen() {
			a.blocked.add(k)
		}
	})
	row.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(12).Children(func() {
			if k.Rank > 0 {
				color := ui.RGBA(247, 241, 230, 0.42)
				if k.Rank <= 3 {
					color = ui.Hex("#E3A27F")
				}
				ui.Textf(c, "%02d", k.Rank).Font(displayFont).FontSize(17).FontWeight(400).
					TextColor(color).Width(28).FontFeatures("tnum")
			} else {
				ui.Box(c).Width(0)
			}
			a.poster(c, k.Cover, 9).Width(46).Height(60).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, k.Title).FontSize(13).FontWeight(600).LineHeight(1.3).MaxLines(2)
				if k.Sub != "" {
					ui.Text(c, k.Sub).FontSize(10.5).TextColor(t.TextMuted).SingleLine()
				}
			})
			if k.HeatText != "" {
				ui.Text(c, k.HeatText).FontSize(9.5).TextColor(ui.RGBA(247, 241, 230, 0.55)).
					Font("monospace").Margin(0, 4, 0, 0)
			}
			if saved {
				ui.Box(c).Size(15, 15).Draw(func(p *ui.Painter, r ui.Rect) { iconStarOn(p, r, t.TextMuted) })
			}
		})
		pressedTint(c, row, ui.RGBA(247, 241, 230, 0.06))
	})
	if row.Clicked() {
		a.router.Push("/series/" + k.ID)
	}
}

// --- 排行榜 ---

func (a *app) rankBody(c *ui.Context) {
	content, board := a.rankContent, a.rankBoard
	f := a.feed("rank:"+content+":"+board, func() *feed {
		f := newFeed(a.rankFetcher(content, board))
		f.onPage = func(p page) {
			if len(p.contents) == 0 {
				return
			}
			a.rankContents = p.contents
			if a.rankContent == "" { // the segment of the server's choice
				n := 0
				for _, rc := range p.contents {
					if rc.ID == "" || len(rc.Boards) == 0 || strings.Contains(rc.Name, "演员") {
						continue
					}
					if rc.Selected {
						a.rankIdx = n
					}
					n++
				}
			}
		}
		return f
	})
	var contents []model.RankContent
	for _, rc := range a.rankContents {
		if rc.ID != "" && len(rc.Boards) > 0 && !strings.Contains(rc.Name, "演员") {
			contents = append(contents, rc)
		}
	}
	if len(contents) >= 2 {
		labels := make([]string, len(contents))
		for i, rc := range contents {
			labels[i] = rc.Name
		}
		idx := min(a.rankIdx, len(contents)-1)
		ui.Row(c).Padding(2, gridPad, 2, gridPad).Children(func() {
			ui.Segmented(c.Key("rank-content"), &idx, labels...).FillWidth()
		})
		if idx != a.rankIdx {
			a.rankIdx = idx
			a.rankContent, a.rankBoard = contents[idx].ID, ""
		}
	}
	cur := a.currentRankContent(contents)
	var boards []model.RankBoard
	for _, rc := range contents {
		if rc.ID == cur {
			boards = rc.Boards
		}
	}
	if len(boards) > 1 {
		ui.ScrollHorizontal(c).FillWidth().Scrollbars(false).PaddingX(gridPad).Children(func() {
			ui.Row(c).Gap(4).Children(func() {
				for _, b := range boards {
					on := b.ID == a.rankBoard || (a.rankBoard == "" && b.Selected)
					if a.chip(c, "board:"+b.ID, b.Name, on) {
						a.rankBoard = b.ID
					}
				}
			})
		})
	}
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		a.theaterRankFeed(c, f)
	})
}

// currentRankContent is the content whose charts show: the one chosen,
// else the one the server chose.
func (a *app) currentRankContent(contents []model.RankContent) string {
	if a.rankContent != "" {
		return a.rankContent
	}
	for _, rc := range contents {
		if rc.Selected {
			return rc.ID
		}
	}
	if len(contents) > 0 {
		return contents[0].ID
	}
	return ""
}

// --- 新剧上线 ---

func (a *app) newBody(c *ui.Context) {
	today := time.Now().Format("20060102")
	date := a.newDate
	f := a.feed("new:"+date, func() *feed {
		f := newFeed(a.newFetcher(date))
		f.onPage = func(p page) {
			if len(p.dates) > 0 {
				a.newDates = p.dates
			}
		}
		return f
	})
	if len(a.newDates) > 0 {
		ui.ScrollHorizontal(c).FillWidth().Scrollbars(false).PaddingX(gridPad).Children(func() {
			ui.Row(c).Gap(4).Children(func() {
				for _, d := range a.newDates {
					on := d == a.newDate || (a.newDate == "" && d == today)
					if a.chip(c, "day:"+d, dayLabel(d, today), on) {
						a.newDate = d
						if d == today {
							a.newDate = ""
						}
					}
				}
			})
		})
	}
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		a.listFeed(c, f, "这一天没有新剧")
	})
}

// dayLabel names a day of the calendar (YYYYMMDD) as people say it.
func dayLabel(d, today string) string {
	day, err := time.ParseInLocation("20060102", d, time.Local)
	now, err2 := time.ParseInLocation("20060102", today, time.Local)
	if err != nil || err2 != nil {
		return d
	}
	switch int(day.Sub(now).Hours() / 24) {
	case 0:
		return "今天"
	case 1:
		return "明天"
	case -1:
		return "昨天"
	}
	return fmt.Sprintf("%d月%d日", day.Month(), day.Day())
}

// --- 热搜 ---

func (a *app) hotBody(c *ui.Context, title string) {
	t := c.Theme()
	if a.hot == nil && !a.hotLoading && a.hotErr == nil {
		a.loadHot()
	}
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).Padding(4, gridPad, 110, gridPad).Gap(16).Children(func() {
			switch {
			case a.hot == nil && a.hotErr != nil:
				ui.Column(c).FillWidth().Padding(20).Center().Gap(10).Children(func() {
					ui.Text(c, "加载失败").FontSize(15).FontWeight(600)
					ui.Text(c, friendly(a.hotErr)).FontSize(13).TextColor(t.TextMuted)
					if ui.Button(c.Key("hot-retry"), "重试").Clicked() {
						a.hotErr = nil
						a.loadHot()
					}
				})
			case a.hot == nil:
				ui.Column(c).FillWidth().Padding(20).Center().Children(func() {
					ui.Spinner(c).FontSize(20).Label("正在加载")
				})
			default:
				if len(a.hot.Guesses) > 0 {
					ui.Text(c, "猜你想搜").FontSize(15).Bold()
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for _, g := range a.hot.Guesses {
							if a.chip(c, "guess:"+g.SeriesID, g.Title, false) {
								a.query = g.Title
								a.router.Push("/search?q=" + url.QueryEscape(g.Title))
							}
						}
					})
				}
				for _, b := range a.hot.Boards {
					items := a.blocked.visibleHotItems(b.Items)
					if len(items) == 0 && len(b.Topics) == 0 {
						continue
					}
					ui.Text(c, b.Name).FontSize(15).Bold()
					for _, it := range items {
						a.hotRow(c, it)
					}
					for _, tp := range b.Topics {
						a.hotTopicRow(c, tp)
					}
				}
			}
		})
	})
}

func (a *app) hotRow(c *ui.Context, it model.HotItem) {
	t := c.Theme()
	row := mobile.ListRow(c.Key("hot:"+it.SeriesID), mobile.RowOptions{
		Title:    it.Title,
		Subtitle: hotSub(it),
		Leading:  func() { a.poster(c, it.CoverURL, 8).Size(44, 58) },
		Trailing: func() {
			ui.Textf(c, "%d", it.Position).FontSize(15).FontWeight(700).TextColor(t.TextMuted).FontFeatures("tnum")
		},
	})
	if row.Clicked() {
		a.router.Push("/series/" + it.SeriesID)
	}
}

func (a *app) hotTopicRow(c *ui.Context, tp model.HotTopic) {
	t := c.Theme()
	row := mobile.ListRow(c.Key("topic:"+tp.ID), mobile.RowOptions{
		Title:    tp.Title,
		Subtitle: tp.Heat,
		Leading: func() {
			ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) { iconFlame(p, r, t.TextMuted) })
		},
	})
	if row.Clicked() {
		q := tp.Query
		if q == "" {
			q = tp.Title
		}
		a.query = q
		a.router.Push("/search?q=" + url.QueryEscape(q))
	}
}

func hotSub(it model.HotItem) string {
	if it.SearchScore != "" {
		return it.SearchScore
	}
	if it.Heat != "" {
		return it.Heat
	}
	return episodeCount(it.EpisodeCount)
}

func (a *app) loadHot() {
	if a.hotLoading || a.client == nil {
		return
	}
	a.hotLoading = true
	go func() {
		ctx, cancel := contextTimeout(60 * time.Second)
		defer cancel()
		h, err := a.client.HotSearch(ctx)
		a.update(func() { a.hot, a.hotErr, a.hotLoading = h, err, false })
	}()
}

// --- 搜索 ---

func (a *app) searchPage(c *ui.Context, q string) {
	q = strings.TrimSpace(q)
	if q != "" && q != a.routeQuery {
		// A search opened at its address, as a hot search does: put its
		// words in the field.
		a.query, a.routeQuery = q, q
	}
	if q == "" {
		a.routeQuery = ""
		if a.query != "" {
			q = strings.TrimSpace(a.query)
		}
	}
	a.topBar(c, "搜索", false, nil)
	field := ui.SearchField(c.Key("search"), &a.query).Placeholder("搜索短剧").Label("搜索短剧").
		Bind(&a.searchField).Margin(4, gridPad, 8, gridPad)
	if field.Submitted() {
		a.router.Push("/search?q=" + url.QueryEscape(strings.TrimSpace(a.query)))
	}
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		if q == "" {
			a.hotBody(c, "大家都在搜")
			return
		}
		f := a.feed("search:"+q, func() *feed {
			f := newFeed(a.searchFetcher(q))
			f.order = orderSeasons
			return f
		})
		a.cardGrid(c, f, "没有找到“"+q+"”相关的短剧，换个词试试")
	})
}

// --- 我的 ---

func (a *app) minePage(c *ui.Context) {
	t := c.Theme()
	a.topBar(c, "我的", false, nil)
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Gap(18).Padding(0, 0, 28, 0).Children(func() {
				ui.Row(c).Padding(20, gridPad, 8, gridPad).Gap(14).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(56, 56).Radius(16).Background(brand).Center().Children(func() {
						ui.Box(c).Size(30, 30).Draw(func(p *ui.Painter, r ui.Rect) { iconCheck(p, r, ui.RGB(255, 255, 255)) })
					})
					ui.Column(c).Gap(2).Children(func() {
						ui.Text(c, "安心果").FontSize(22).Bold()
						ui.Text(c, "无广告 · 不烧心").FontSize(13).TextColor(t.TextMuted)
					})
				})
				ui.Column(c).PaddingX(gridPad).Children(func() {
					mobile.Section(c, "我的", func() {
						a.mineRow(c, "fav", "收藏", fmt.Sprintf("%d 部", len(a.favs.list)), iconStarOn, func() { a.router.Push("/favorites") })
						a.mineRow(c, "history", "最近播放", fmt.Sprintf("%d 部", len(a.hist.list)), iconClock, func() { a.router.Push("/history") })
						a.mineRow(c, "blocked", "已屏蔽的短剧", fmt.Sprintf("%d 部", len(a.blocked.list)), iconClose, func() { a.router.Push("/blocked") })
					})
				})
				ui.Column(c).PaddingX(gridPad).Children(func() {
					mobile.Section(c, "设置", func() {
						a.mineRow(c, "settings", "设置", "弹幕、签名服务、缓存", iconSettings, func() { a.router.Push("/settings") })
					})
				})
				ui.Column(c).PaddingX(gridPad).Gap(4).Children(func() {
					ui.Text(c, "观看记录、收藏和缓存只保存在本机。").FontSize(12).TextColor(t.TextMuted)
					ui.Text(c, "安心果是开源的学习项目，与红果短剧无关；内容版权归原权利人所有。").FontSize(12).TextColor(t.TextMuted)
				})
			})
		})
	})
}

func (a *app) mineRow(c *ui.Context, key, title, sub string, draw func(*ui.Painter, ui.Rect, ui.Color), onClick func()) {
	t := c.Theme()
	row := mobile.ListRow(c.Key(key), mobile.RowOptions{
		Title:      title,
		Subtitle:   sub,
		Disclosure: true,
		Leading: func() {
			ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, t.Text) })
		},
	})
	if row.Clicked() {
		onClick()
	}
}

// --- shared ---

// feed returns the feed of key, making it with mk the first time.
func (a *app) feed(key string, mk func() *feed) *feed {
	f := a.feeds[key]
	if f == nil {
		f = mk()
		a.feeds[key] = f
	}
	return f
}

func favLabel(saved bool) string {
	if saved {
		return "取消收藏"
	}
	return "收藏"
}
