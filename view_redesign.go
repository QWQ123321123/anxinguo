package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// displayFont is the serif of the titles; Android's serif falls back to
// its CJK serif, which gives the warm paper pages their editorial voice.
const displayFont = "serif"

// pressedTint is the quiet darkening a card gets while the finger is on
// it, so a tap shows before the next page does.
func pressedTint(c *ui.Context, b ui.Element, tint ui.Color) {
	if b.Pressed() {
		ui.Box(c).Absolute().Fill().PassThrough().Background(tint)
	}
}

// dock is the floating 首页 / 剧场 / 我的 bar.
func (a *app) dock(c *ui.Context) {
	onTheater := a.router.Path() == "/theater"
	dark := onTheater || c.Theme().Dark
	bg, ink, muted, line := cSurface, cInk, cMuted, cLine
	if dark {
		bg, ink, muted, line = ui.RGBA(20, 26, 22, 0.94), cCream, ui.RGBA(247, 241, 230, 0.58), ui.RGBA(247, 241, 230, 0.1)
	}
	b := ui.Box(c).Absolute().Left(16).Right(16).Bottom(12).Height(64).Radius(32).
		Background(bg).Border(1, line).Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.18))
	b.Children(func() {
		ui.Row(c).Fill().Padding(0, 7, 0, 7).Children(func() {
			a.dockTab(c, 0, "首页", iconHome, onTheater, ink, muted)
			a.dockTab(c, 1, "剧场", iconTheater, onTheater, ink, muted)
			a.dockTab(c, 2, "我的", iconMine, onTheater, ink, muted)
		})
	})
}

func (a *app) dockTab(c *ui.Context, tab int, label string, draw func(*ui.Painter, ui.Rect, ui.Color), onTheater bool, ink, muted ui.Color) {
	active := a.tab == tab
	tabColor := muted
	iconColor := muted
	labelWeight := 500
	var iconBg ui.Color
	if active {
		tabColor, labelWeight = ink, 600
		if onTheater {
			iconBg = cCream
			iconColor = cInk
		} else {
			iconBg = cInk
			iconColor = cCream
		}
	}
	b := ui.ButtonBase(c.Key(fmt.Sprintf("dock:%d", tab))).Grow(1).Height(52).Radius(26).
		Label(label).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Column(c).Fill().Center().Gap(2).Children(func() {
			ib := ui.Box(c).Size(34, 27).Radius(14).Center()
			if iconBg != (ui.Color{}) {
				ib.Background(iconBg)
			}
			ib.Children(func() {
				ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, iconColor) })
			})
			ui.Text(c, label).FontSize(10.5).FontWeight(labelWeight).TextColor(tabColor)
		})
		pressedTint(c, b, ui.RGBA(5, 7, 6, 0.08))
	})
	if b.Clicked() && !active {
		switch tab {
		case 0:
			a.router.Push("/discover")
		case 1:
			a.router.Push("/theater")
		case 2:
			a.router.Push("/mine")
		}
	}
}

// homePage is 首页: the editorial greeting, a way into search, the weekly
// pick and the poster wall. The List builds only the rows in view, so a
// long recommendation wall does not build every cover on each pass.
func (a *app) homePage(c *ui.Context) {
	cards := a.home.visibleCards(a.blocked)
	if a.home.more && len(cards) < 7 {
		a.loadMore(a.home)
	}
	if len(cards) == 0 {
		ui.List(c, &a.homeList, 1, func(i int) { a.homeHeader(c, cards) }).
			Fill().Padding(8, 18, 108, 18)
		return
	}
	rows := (len(cards) - 1 + 1) / 2
	a.homeList.Key = func(i int) any {
		if i == 0 {
			return "home-header"
		}
		return cards[1+(i-1)*2].ID
	}
	ui.List(c, &a.homeList, rows+1, func(i int) {
		if i == 0 {
			a.homeHeader(c, cards)
			return
		}
		a.homePosterRow(c, cards, i)
	}).Fill().Padding(8, 18, 108, 18)
}

func (a *app) homeHeader(c *ui.Context, cards []card) {
	a.homeTop(c)
	a.homeIntro(c)
	a.searchButton(c)
	a.homeQuickChips(c)
	if len(cards) == 0 {
		ui.Box(c).Height(240).Children(func() {
			a.feedState(c, a.home, "暂时没有推荐")
		})
		return
	}
	a.featureCard(c, cards[0])
	a.sectionHead(c, "正在热映", fmt.Sprintf("%d 部", len(cards)), func() { a.openTheater(0) })
}

func (a *app) homePosterRow(c *ui.Context, cards []card, row int) {
	start := 1 + (row-1)*2
	w, _ := c.Size()
	cell := (w - 36 - 13) / 2
	ui.Row(c).Gap(13).Children(func() {
		a.seriesTile(c, cards[start], cell)
		if start+1 < len(cards) {
			a.seriesTile(c, cards[start+1], cell)
		}
	})
	if row >= (len(cards)-1+1)/2 && a.home.more {
		a.loadMore(a.home)
	}
}

func (a *app) homeTop(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Children(func() {
			ui.Box(c).Size(30, 30).Radius(15).Background(cInk).Center().Children(func() {
				ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, r ui.Rect) { iconLeaf(p, r, cCream) })
			})
			ui.Column(c).Gap(0).Children(func() {
				ui.Text(c, "安心果").FontSize(15).FontWeight(700).LetterSpacing(0.2)
				ui.Text(c, "AD-FREE THEATER").FontSize(8).FontWeight(500).LetterSpacing(1.1).
					TextColor(cMuted).Font("monospace")
			})
		})
		if a.iconButton(c, "home-search", "搜索", iconSearch).Clicked() {
			a.router.Push("/search")
		}
		if a.iconButton(c, "home-settings", "设置", iconSettings).Clicked() {
			a.router.Push("/settings")
		}
	})
}

func (a *app) homeIntro(c *ui.Context) {
	now := time.Now()
	week := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[int(now.Weekday())]
	ui.Row(c).Gap(10).AlignItems(ui.Start).Margin(20, 0, 0, 0).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			ui.Textf(c, "%s · %s · 留一盏灯", week, now.Format("15:04")).FontSize(10).
				FontWeight(500).LetterSpacing(1.2).TextColor(cMuted).Font("monospace")
			ui.Text(c, "今晚，看一点").Font(displayFont).FontSize(34).FontWeight(600).
				LetterSpacing(-0.8).LineHeight(1.15).Margin(7, 0, 0, 0)
			ui.Text(c, "好故事。").Font(displayFont).FontSize(34).FontWeight(600).
				LetterSpacing(-0.8).LineHeight(1.15).TextColor(cAccent)
			ui.Text(c, "短剧、悬疑、古装。没有广告，也不烧心。").FontSize(11.5).
				LineHeight(1.45).TextColor(cMuted).Margin(7, 0, 0, 0)
		})
		ui.Box(c).Size(48, 48).Radius(24).Shrink(0).Border(1, cAccent.Alpha(0.3)).Center().
			Children(func() {
				ui.Column(c).Gap(0).Center().Children(func() {
					ui.Text(c, "安心").Font(displayFont).FontSize(10).LineHeight(1.25).TextColor(cAccent)
					ui.Text(c, "入戏").Font(displayFont).FontSize(10).LineHeight(1.25).TextColor(cAccent)
				})
			})
	})
}

func (a *app) searchButton(c *ui.Context) {
	b := ui.ButtonBase(c.Key("home-search-button")).FillWidth().Height(46).Radius(23).
		Background(cSurface).Border(1, cLine).Padding(0, 14, 0, 14).Margin(16, 0, 0, 0).
		Label("搜索片名、演员、题材").Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(9).Children(func() {
			ui.Box(c).Size(17, 17).Draw(func(p *ui.Painter, r ui.Rect) { iconSearch(p, r, cInkSoft) })
			ui.Text(c, "搜索片名、演员、题材").FontSize(12).TextColor(cMuted).Grow(1)
			ui.Text(c, "SEARCH").FontSize(8).FontWeight(500).LetterSpacing(1).
				TextColor(cMuted).Font("monospace").Padding(4, 6, 4, 6).Radius(5).Border(1, cLine)
		})
	})
	if b.Clicked() {
		a.router.Push("/search")
	}
}

func (a *app) homeQuickChips(c *ui.Context) {
	ui.Row(c).Gap(8).Margin(12, 0, 0, 0).Children(func() {
		a.quickChip(c, "home-chip-pick", "推荐", true, func() {})
		a.quickChip(c, "home-chip-hot", "热播", false, func() { a.openTheater(0) })
		a.quickChip(c, "home-chip-new", "新剧", false, func() { a.openTheater(1) })
		a.quickChip(c, "home-chip-search", "热搜", false, func() { a.openTheater(2) })
	})
}

func (a *app) quickChip(c *ui.Context, key, label string, on bool, fn func()) {
	b := ui.ButtonBase(c.Key(key)).Height(34).Radius(17).Padding(0, 14, 0, 14).
		Label(label).Cursor(ui.CursorPointer)
	if on {
		b.Background(cInk)
	} else {
		b.Background(ui.RGBA(255, 252, 246, 0.4)).Border(1, cLine)
	}
	b.Children(func() {
		color := cInkSoft
		if on {
			color = cSurface
		}
		ui.Text(c, label).FontSize(11.5).FontWeight(500).TextColor(color)
	})
	if b.Clicked() {
		fn()
	}
}

func (a *app) featureCard(c *ui.Context, k card) {
	b := ui.ButtonBase(c.Key("feature:" + k.ID)).FillWidth().Height(190).Radius(24).
		Clip().Background(cNight).Label(k.Title).Cursor(ui.CursorPointer)
	b.Children(func() {
		a.poster(c, k.Cover, 0).Absolute().Fill()
		ui.Box(c).Absolute().Fill().LinearGradient(ui.LinearGradient{
			From: ui.RGBA(5, 7, 6, 0.18), To: ui.RGBA(5, 7, 6, 0.86), Angle: 180,
		})
		ui.Box(c).Absolute().Fill().LinearGradient(ui.LinearGradient{
			From: ui.RGBA(5, 7, 6, 0.78), To: ui.RGBA(5, 7, 6, 0), Angle: 0,
		})
		ui.Column(c).Absolute().Left(18).Right(90).Bottom(16).Gap(6).Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(16, 1).Background(cAccent)
				ui.Text(c, "WEEKLY EDIT · 07").FontSize(8.5).FontWeight(500).LetterSpacing(1.4).
					TextColor(ui.RGBA(255, 255, 255, 0.68)).Font("monospace")
			})
			ui.Text(c, k.Title).Font(displayFont).FontSize(23).FontWeight(600).LineHeight(1.12).
				TextColor(cCream).MaxLines(2)
			ui.Text(c, k.Sub+" · 编辑精选").FontSize(10.5).TextColor(ui.RGBA(255, 255, 255, 0.64))
		})
		ui.Box(c).Absolute().Right(16).Bottom(16).Size(48, 48).Radius(24).Background(cAccent).Center().
			Children(func() {
				ui.Box(c).Size(17, 17).Draw(func(p *ui.Painter, r ui.Rect) { iconPlay(p, r, cCream) })
			})
		pressedTint(c, b, ui.RGBA(5, 7, 6, 0.10))
	})
	if b.Clicked() {
		a.router.Push("/series/" + k.ID)
	}
}

func (a *app) sectionHead(c *ui.Context, title, count string, all func()) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Margin(22, 0, 12, 0).Children(func() {
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "NOW SHOWING / "+count).FontSize(8.5).FontWeight(500).LetterSpacing(1.4).
				TextColor(cMuted).Font("monospace")
			ui.Text(c, title).Font(displayFont).FontSize(21).FontWeight(600).LetterSpacing(-0.3)
		})
		ui.Spacer(c)
		b := ui.ButtonBase(c.Key("all-shows")).Height(32).Padding(0, 4, 0, 4).Label("全部").Cursor(ui.CursorPointer)
		b.Children(func() {
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "全部").FontSize(11.5).FontWeight(600).TextColor(cAccent)
				ui.Box(c).Size(12, 12).Draw(func(p *ui.Painter, r ui.Rect) { iconChevron(p, r, cAccent) })
			})
		})
		if b.Clicked() {
			all()
		}
	})
}

// seriesTile is a cover, its overlaid heat and rank, then its title and
// one line of metadata.
func (a *app) seriesTile(c *ui.Context, k card, width float32) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key("series:" + k.ID)).Width(width).Label(k.Title).Cursor(ui.CursorPointer)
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
		ui.Column(c).Children(func() {
			h := width * 4 / 3
			poster := a.poster(c, k.Cover, 18).Width(width).Height(h)
			poster.Children(func() {
				ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(h * 0.48).
					LinearGradient(ui.LinearGradient{
						From: ui.RGBA(5, 7, 6, 0), To: ui.RGBA(5, 7, 6, 0.82), Angle: 180,
					})
				if k.Rank > 0 {
					ui.Textf(c, "TOP %d", k.Rank).FontSize(8.5).FontWeight(700).LetterSpacing(0.6).
						TextColor(cCream).Padding(3, 6, 3, 6).Radius(5).Background(cAccent).
						Absolute().Top(9).Left(9).Font("monospace")
				}
				if k.HeatText != "" {
					hb := ui.Row(c).Absolute().Left(9).Bottom(9).Height(22).Padding(0, 7, 0, 5).
						Radius(11).Background(ui.RGBA(5, 7, 6, 0.46)).AlignItems(ui.Center).Gap(4)
					hb.Children(func() {
						ui.Box(c).Size(11, 11).Draw(func(p *ui.Painter, r ui.Rect) { iconFlame(p, r, ui.Hex("#E9A07C")) })
						ui.Text(c, k.HeatText).FontSize(8.5).FontWeight(500).TextColor(ui.RGBA(255, 255, 255, 0.82)).Font("monospace")
					})
				}
				if w, ok := a.hist.get(k.ID); ok {
					if _, frac := w.episodeState(w.Episode); frac > 0 && frac < 1 {
						ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(3).Background(ui.RGBA(0, 0, 0, 0.28))
						ui.Box(c).Absolute().Left(0).Bottom(0).Height(3).Width(width * float32(frac)).Background(cAccent)
					}
				}
			})
			ui.Text(c, k.Title).FontSize(13.5).FontWeight(600).LineHeight(1.38).
				MaxLines(2).Margin(8, 0, 0, 0)
			if k.Sub != "" {
				ui.Text(c, k.Sub).FontSize(10.5).TextColor(t.TextMuted).SingleLine().Margin(3, 0, 0, 0)
			}
		})
		pressedTint(c, b, ui.RGBA(5, 7, 6, 0.10))
	})
	if b.Clicked() {
		a.router.Push("/series/" + k.ID)
	}
	return b
}

// pageBar is the header of the paper pages under 我的: a way back, the
// page's name in the editorial serif, and a small issue line above it.
func (a *app) pageBar(c *ui.Context, title string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(11).Padding(8, 14, 10, 14).Children(func() {
		b := ui.ButtonBase(c.Key("page-back:"+title)).Size(40, 40).Radius(20).Center().
			Background(cSurface).Border(1, cLine).Label("返回").Cursor(ui.CursorPointer)
		b.Children(func() {
			ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) { iconBack(p, r, cInk) })
		})
		if b.Clicked() {
			if a.router.CanGoBack() {
				a.router.Back()
			} else {
				a.router.Replace("/mine")
			}
		}
		ui.Column(c).Gap(0).Children(func() {
			ui.Text(c, "ANXINGUO / 安心果").FontSize(8).FontWeight(500).LetterSpacing(1.2).
				TextColor(cMuted).Font("monospace")
			ui.Text(c, title).Font(displayFont).FontSize(25).FontWeight(600).LetterSpacing(-0.5)
		})
		ui.Spacer(c)
	})
}

func (a *app) openTheater(tab int) {
	a.theaterTab = tab
	if a.router.Path() == "/theater" {
		return
	}
	a.router.Push("/theater")
}
