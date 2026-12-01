package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// mineShelfLimit bounds the preview on 我的; the full lists have pages of
// their own and scroll lazily.
const mineShelfLimit = 24

// minePageNew is 我的: the warm profile head, the series being watched,
// the way to the shelves, and the shelf itself.
func (a *app) minePageNew(c *ui.Context) {
	t := c.Theme()
	hist := a.hist.list
	finished := 0
	for _, w := range hist {
		if w.Done || w.Finished {
			finished++
		}
	}
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).Children(func() {
			a.mineHero(c, hist, finished)
			if len(hist) > 0 {
				a.continueCard(c, hist[0])
			}
			a.mineActions(c)
			a.mineShelf(c, t)
			ui.Text(c, "观看记录、收藏和屏蔽只保存在本机。").FontSize(9.5).LineHeight(1.55).
				TextColor(cMuted).TextAlign(ui.Center).Margin(26, 18, 0, 18)
			ui.Text(c, "安心果是开源的学习项目，与红果短剧无关。").FontSize(9.5).LineHeight(1.55).
				TextColor(cMuted).TextAlign(ui.Center).Margin(3, 18, 116, 18)
		})
	})
}

func (a *app) mineHero(c *ui.Context, hist []watch, finished int) {
	ui.Box(c).FillWidth().Clip().LinearGradient(ui.LinearGradient{
		From: cWarm, To: cMint, Angle: 145,
	}).Children(func() {
		ui.Box(c).Absolute().Right(-60).Top(58).Size(230, 230).Radius(115).
			Border(1, ui.RGBA(23, 27, 24, 0.07))
		ui.Box(c).Absolute().Right(-95).Top(24).Size(300, 300).Radius(150).
			Border(1, ui.RGBA(23, 27, 24, 0.035))
		ui.Column(c).Padding(18, 18, 40, 18).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Children(func() {
					ui.Box(c).Size(30, 30).Radius(15).Background(cInk).Center().Children(func() {
						ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, r ui.Rect) { iconLeaf(p, r, cCream) })
					})
					ui.Column(c).Gap(0).Children(func() {
						ui.Text(c, "安心果").FontSize(15).FontWeight(700)
						ui.Text(c, "MY THEATER").FontSize(8).FontWeight(500).LetterSpacing(1.1).
							TextColor(ui.RGBA(23, 27, 24, 0.48)).Font("monospace")
					})
				})
				if a.iconButton(c, "mine-settings", "设置", iconSettings).Clicked() {
					a.router.Push("/settings")
				}
			})

			ui.Row(c).Gap(15).AlignItems(ui.Center).Margin(25, 0, 0, 0).Children(func() {
				ui.Box(c).Size(70, 70).Radius(35).Shrink(0).Background(cJade).
					Border(1, ui.RGBA(255, 255, 255, 0.5)).Center().Children(func() {
					ui.Text(c, "安").Font(displayFont).FontSize(27).FontWeight(600).TextColor(cCream)
				})
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, "安心果").Font(displayFont).FontSize(25).FontWeight(600).LetterSpacing(-0.4)
					ui.Text(c, "无广告 · 不烧心").FontSize(11).TextColor(ui.RGBA(23, 27, 24, 0.58))
					ui.Row(c).Gap(4).AlignItems(ui.Center).Height(22).Padding(0, 7, 0, 7).
						Radius(6).Background(ui.RGBA(255, 255, 255, 0.46)).Border(1, ui.RGBA(47, 93, 74, 0.12)).
						Children(func() {
							ui.Box(c).Size(4, 4).Radius(2).Background(cJade)
							ui.Text(c, "本机片单 · 不同步").FontSize(8.5).TextColor(cJade)
						})
				})
			})

			ui.Row(c).Gap(30).Margin(22, 0, 0, 0).Children(func() {
				a.mineStat(c, len(a.favs.list), "收藏")
				a.mineStat(c, len(hist), "已看")
				a.mineStat(c, finished, "已看完")
			})
		})
	})
}

func (a *app) mineStat(c *ui.Context, n int, label string) {
	ui.Column(c).Gap(3).Children(func() {
		ui.Textf(c, "%d", n).Font(displayFont).FontSize(20).FontWeight(600).
			LetterSpacing(-0.4).FontFeatures("tnum")
		ui.Text(c, label).FontSize(9.5).TextColor(ui.RGBA(23, 27, 24, 0.5)).LetterSpacing(0.3)
	})
}

func (a *app) continueCard(c *ui.Context, w watch) {
	b := ui.ButtonBase(c.Key("continue:"+w.SeriesID)).FillWidth().Height(80).Radius(18).
		Background(ui.RGBA(255, 252, 246, 0.9)).Border(1, ui.RGBA(23, 27, 24, 0.06)).
		Shadow(0, 12, 30, 0, ui.RGBA(23, 27, 24, 0.09)).
		Padding(10, 12, 10, 12).Margin(-26, 18, 0, 18).Label("继续观看 " + w.Title).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(11).Children(func() {
			a.poster(c, w.Cover, 9).Width(44).Height(58).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, w.Title).FontSize(12.5).FontWeight(600).SingleLine()
				ui.Textf(c, "第 %d 集 · 看到 %s", w.Episode, formatTime(time.Duration(w.Position*float64(time.Second)))).
					FontSize(9.5).TextColor(cMuted).SingleLine()
				ui.Box(c).FillWidth().Height(2).Radius(1).Background(ui.RGBA(23, 27, 24, 0.1)).Margin(4, 0, 0, 0).
					Children(func() {
						frac := float32(0)
						if e, ok := w.episode(w.Episode); ok && e.Duration > 0 {
							frac = float32(min(1, e.Position/e.Duration))
						}
						ui.Box(c).Height(2).WidthPercent(max(2, 100*frac)).Radius(1).Background(cAccent)
					})
			})
			ui.Box(c).Size(35, 35).Radius(18).Background(cInk).Center().Shrink(0).Children(func() {
				ui.Box(c).Size(12, 12).Draw(func(p *ui.Painter, r ui.Rect) { iconPlay(p, r, cCream) })
			})
		})
		pressedTint(c, b, ui.RGBA(23, 27, 24, 0.06))
	})
	if b.Clicked() {
		a.play(w.SeriesID, w.Episode, max(0, w.Position-3))
	}
}

func (a *app) mineActions(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(6).Margin(22, 18, 0, 18).Children(func() {
		a.mineAction(c, "历史", fmt.Sprintf("%d", len(a.hist.list)), iconClock, func() { a.router.Push("/history") })
		a.mineAction(c, "收藏", fmt.Sprintf("%d", len(a.favs.list)), iconStarOn, func() { a.router.Push("/favorites") })
		a.mineAction(c, "已屏蔽", fmt.Sprintf("%d", len(a.blocked.list)), iconClose, func() { a.router.Push("/blocked") })
		a.mineAction(c, "设置", "", iconSettings, func() { a.router.Push("/settings") })
	})
}

func (a *app) mineAction(c *ui.Context, label, count string, draw func(*ui.Painter, ui.Rect, ui.Color), fn func()) {
	b := ui.ButtonBase(c.Key("mine-action:" + label)).Grow(1).Label(label).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Column(c).Center().Gap(7).Children(func() {
			box := ui.Box(c).Size(44, 44).Radius(15).Background(cSurface).Border(1, cLine).Center()
			box.Children(func() {
				ui.Box(c).Size(19, 19).Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, cInkSoft) })
				if count != "" {
					ui.Text(c, count).FontSize(8).FontWeight(600).TextColor(cMuted).
						Absolute().Top(3).Right(5).Font("monospace")
				}
			})
			ui.Text(c, label).FontSize(9.5).TextColor(cMuted)
		})
	})
	if b.Clicked() {
		fn()
	}
}

func (a *app) mineShelf(c *ui.Context, t *ui.Theme) {
	tabs := [...]string{"历史", "收藏", "已看完"}
	ui.Row(c).FillWidth().Gap(26).Margin(26, 18, 0, 18).Children(func() {
		for i, label := range tabs {
			on := a.mineTab == i
			b := ui.ButtonBase(c.Key(fmt.Sprintf("mine-tab:%d", i))).Height(34).
				Padding(0, 0, 0, 0).Label(label).Cursor(ui.CursorPointer)
			b.Children(func() {
				color := cMuted
				weight := 500
				if on {
					color, weight = cInk, 600
				}
				ui.Column(c).Gap(7).Children(func() {
					ui.Text(c, label).FontSize(13).FontWeight(weight).TextColor(color)
					if on {
						ui.Box(c).FillWidth().Height(2).Radius(1).Background(cAccent)
					} else {
						ui.Box(c).FillWidth().Height(2)
					}
				})
			})
			if b.Clicked() && !on {
				a.mineTab = i
			}
		}
	})

	if a.mineTab == 0 {
		ui.Row(c).Gap(7).Margin(14, 18, 14, 18).Children(func() {
			a.mineFilterChip(c, "全部", "all")
			a.mineFilterChip(c, "已看完", "finished")
			a.mineFilterChip(c, "未看完", "watching")
		})
	} else {
		ui.Box(c).Height(14)
	}

	ui.Column(c).Padding(0, 18, 0, 18).Children(func() {
		switch a.mineTab {
		case 1:
			a.mineFavorites(c)
		case 2:
			a.mineHistoryGrid(c, true)
		default:
			a.mineHistoryGrid(c, false)
		}
	})
}

func (a *app) mineFilterChip(c *ui.Context, label, value string) {
	on := a.mineFilter == value
	b := ui.ButtonBase(c.Key("mine-filter:"+value)).Height(28).Radius(14).Padding(0, 11, 0, 11).
		Label(label).Cursor(ui.CursorPointer)
	if on {
		b.Background(cInk)
	} else {
		b.Border(1, cLine)
		b.Background(ui.RGBA(255, 252, 246, 0.3))
	}
	b.Children(func() {
		color := cMuted
		if on {
			color = cSurface
		}
		ui.Text(c, label).FontSize(10.5).FontWeight(500).TextColor(color)
	})
	if b.Clicked() && !on {
		a.mineFilter = value
	}
}

func (a *app) mineHistoryGrid(c *ui.Context, finishedOnly bool) {
	var items []watch
	for _, w := range a.hist.list {
		done := w.Done || w.Finished
		switch {
		case finishedOnly && !done:
		case a.mineFilter == "finished" && !done:
		case a.mineFilter == "watching" && done:
		default:
			items = append(items, w)
		}
	}
	if len(items) == 0 {
		a.mineEmpty(c, "这里还空着", "看完的剧会留在这里，方便你哪天想二刷。")
		return
	}
	total := len(items)
	if total > mineShelfLimit {
		items = items[:mineShelfLimit]
	}
	w, _ := c.Size()
	cell := (w - 36 - 18) / 3
	ui.Column(c).Gap(15).Children(func() {
		for i := 0; i < len(items); i += 3 {
			ui.Row(c).Gap(9).Children(func() {
				for j := 0; j < 3 && i+j < len(items); j++ {
					a.mineTile(c, items[i+j], cell)
				}
			})
		}
	})
	if total > len(items) {
		a.shelfMore(c, fmt.Sprintf("查看全部 %d 部", total), "/history")
	}
}

func (a *app) mineFavorites(c *ui.Context) {
	if len(a.favs.list) == 0 {
		a.mineEmpty(c, "还没有收藏", "在剧集页点收藏，或者长按卡片试试。")
		return
	}
	total := len(a.favs.list)
	if total > mineShelfLimit {
		total = mineShelfLimit
	}
	w, _ := c.Size()
	cell := (w - 36 - 18) / 3
	ui.Column(c).Gap(15).Children(func() {
		for i := 0; i < total; i += 3 {
			ui.Row(c).Gap(9).Children(func() {
				for j := 0; j < 3 && i+j < total; j++ {
					f := a.favs.list[i+j]
					a.mineFavoriteTile(c, f, cell)
				}
			})
		}
	})
	if len(a.favs.list) > total {
		a.shelfMore(c, fmt.Sprintf("查看全部 %d 部", len(a.favs.list)), "/favorites")
	}
}

func (a *app) mineTile(c *ui.Context, w watch, cell float32) {
	b := ui.ButtonBase(c.Key("mine-series:" + w.SeriesID)).Width(cell).Label(w.Title).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Column(c).Children(func() {
			h := cell * 4 / 3
			poster := a.poster(c, w.Cover, 13).Width(cell).Height(h)
			poster.Children(func() {
				if e, ok := w.episode(w.Episode); ok && !e.Finished && e.Duration > 0 {
					frac := min(1.0, e.Position/e.Duration)
					ui.Textf(c, "%d%%", int(frac*100)).FontSize(8).FontWeight(600).TextColor(cCream).
						Padding(2, 5, 2, 5).Radius(4).Background(cAccent).Absolute().Top(6).Left(6)
					ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(3).Background(ui.RGBA(0, 0, 0, 0.3))
					ui.Box(c).Absolute().Left(0).Bottom(0).Height(3).Width(cell * float32(frac)).Background(cAccent)
				} else {
					ui.Text(c, "已看完").FontSize(8).FontWeight(600).TextColor(cCream).
						Padding(2, 5, 2, 5).Radius(4).Background(cJade).Absolute().Top(6).Left(6)
				}
			})
			ui.Text(c, w.Title).FontSize(10.5).FontWeight(600).LineHeight(1.3).MaxLines(1).Margin(6, 0, 0, 0)
			sub := fmt.Sprintf("全 %d 集", w.Total)
			if w.Episode > 0 {
				sub = fmt.Sprintf("第 %d 集 · 全 %d 集", w.Episode, w.Total)
			}
			ui.Text(c, sub).FontSize(8.5).TextColor(cMuted).SingleLine().Margin(2, 0, 0, 0)
		})
		pressedTint(c, b, ui.RGBA(23, 27, 24, 0.06))
	})
	if b.Clicked() {
		a.router.Push("/series/" + w.SeriesID)
	}
}

func (a *app) mineFavoriteTile(c *ui.Context, f fav, cell float32) {
	b := ui.ButtonBase(c.Key("mine-fav:" + f.SeriesID)).Width(cell).Label(f.Title).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Column(c).Children(func() {
			a.poster(c, f.Cover, 13).Width(cell).Height(cell * 4 / 3)
			ui.Text(c, f.Title).FontSize(10.5).FontWeight(600).LineHeight(1.3).MaxLines(1).Margin(6, 0, 0, 0)
			ui.Textf(c, "全 %d 集", f.Episodes).FontSize(8.5).TextColor(cMuted).SingleLine().Margin(2, 0, 0, 0)
		})
		pressedTint(c, b, ui.RGBA(23, 27, 24, 0.06))
	})
	if b.Clicked() {
		a.router.Push("/series/" + f.SeriesID)
	}
}

// shelfMore opens the page that shows a full shelf, beyond the preview
// on 我的.
func (a *app) shelfMore(c *ui.Context, label, path string) {
	b := ui.ButtonBase(c.Key("shelf-more:"+path)).FillWidth().Height(40).Radius(12).
		Margin(12, 0, 0, 0).Border(1, cLine).Label(label).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Row(c).Center().Gap(4).Children(func() {
			ui.Text(c, label).FontSize(10.5).TextColor(cMuted)
			ui.Box(c).Size(12, 12).Draw(func(p *ui.Painter, r ui.Rect) { iconChevron(p, r, cMuted) })
		})
	})
	if b.Clicked() {
		a.router.Push(path)
	}
}

func (a *app) mineEmpty(c *ui.Context, title, body string) {
	ui.Column(c).FillWidth().Padding(42, 12, 24, 12).Center().Gap(7).Children(func() {
		ui.Text(c, title).Font(displayFont).FontSize(18).FontWeight(600)
		ui.Text(c, body).FontSize(11).LineHeight(1.6).TextColor(cMuted).TextAlign(ui.Center).MaxWidth(260)
	})
}
