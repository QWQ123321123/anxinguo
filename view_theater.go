package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// theaterPage is 剧场: one dark chapter for the boards the light pages
// lead into. Its content is the same rank, new-release and hot-search
// bodies the app already knows.
func (a *app) theaterPage(c *ui.Context) {
	dark := darkStageTheme()
	ui.Themed(c, dark).Fill().Background(cNight).Children(func() {
		ui.Column(c).Fill().Children(func() {
			ui.Column(c).Padding(18, 18, 0, 18).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Children(func() {
						ui.Box(c).Size(30, 30).Radius(15).Background(cCream).Center().Children(func() {
							ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, r ui.Rect) { iconLeaf(p, r, cInk) })
						})
						ui.Column(c).Gap(0).Children(func() {
							ui.Text(c, "安心果").FontSize(15).FontWeight(700).TextColor(cCream)
							ui.Text(c, "THE THEATER").FontSize(8).FontWeight(500).LetterSpacing(1.1).
								TextColor(ui.RGBA(247, 241, 230, 0.5)).Font("monospace")
						})
					})
					if a.iconButton(c, "theater-search", "搜索", iconSearch).Clicked() {
						a.router.Push("/search")
					}
				})

				ui.Row(c).FillWidth().AlignItems(ui.End).Margin(24, 0, 0, 0).Children(func() {
					ui.Column(c).Grow(1).Children(func() {
						ui.Text(c, "CURATED / 07").FontSize(9).FontWeight(500).LetterSpacing(1.4).
							TextColor(ui.RGBA(247, 241, 230, 0.42)).Font("monospace")
						ui.Text(c, "剧场").Font(displayFont).FontSize(38).FontWeight(600).
							LineHeight(1.05).LetterSpacing(-0.8).TextColor(cCream).Margin(6, 0, 0, 0)
						ui.Text(c, "这周，大家都在看什么。").FontSize(11.5).LineHeight(1.4).
							TextColor(ui.RGBA(247, 241, 230, 0.52)).Margin(7, 0, 0, 0)
					})
					ui.Column(c).AlignItems(ui.End).Children(func() {
						ui.Text(c, "ISSUE").FontSize(8.5).FontWeight(500).LetterSpacing(1.2).
							TextColor(ui.RGBA(247, 241, 230, 0.38)).Font("monospace")
						ui.Text(c, "07").Font(displayFont).FontSize(24).FontWeight(400).
							TextColor(ui.RGBA(247, 241, 230, 0.72))
					})
				})

				a.theaterSegment(c)
			})
			ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
				switch a.theaterTab {
				case 1:
					a.newBody(c)
				case 2:
					a.hotBody(c, "热搜")
				default:
					a.rankBody(c)
				}
			})
		})
	})
}

func (a *app) theaterSegment(c *ui.Context) {
	labels := [...]string{"热播榜", "新剧", "热搜"}
	ui.Row(c).FillWidth().Height(42).Padding(4, 4, 4, 4).Radius(15).
		Background(ui.RGBA(247, 241, 230, 0.06)).Border(1, ui.RGBA(247, 241, 230, 0.08)).
		Margin(20, 0, 0, 0).Children(func() {
		for i, label := range labels {
			on := a.theaterTab == i
			b := ui.ButtonBase(c.Key(fmt.Sprintf("theater-tab:%d", i))).Grow(1).Height(34).
				Radius(11).Label(label).Cursor(ui.CursorPointer)
			if on {
				b.Background(cCream)
			}
			b.Children(func() {
				color := ui.RGBA(247, 241, 230, 0.52)
				weight := 500
				if on {
					color, weight = cInk, 600
				}
				ui.Text(c, label).FontSize(11.5).FontWeight(weight).TextColor(color)
			})
			if b.Clicked() && !on {
				a.theaterTab = i
			}
		}
	})
}

// theaterRankFeed is the 热播榜: the first entry gets the editorial
// spotlight, the rest follow as numbered rows.
func (a *app) theaterRankFeed(c *ui.Context, f *feed) {
	cards := f.visibleCards(a.blocked)
	if len(cards) == 0 {
		a.feedState(c, f, "这个榜单暂时是空的")
		return
	}
	a.theaterList.Key = func(i int) any {
		if i == 0 {
			return "spotlight:" + cards[0].ID
		}
		return cards[i].ID
	}
	ui.List(c, &a.theaterList, len(cards), func(i int) {
		if i == 0 {
			a.theaterSpotlight(c, cards[0])
			if len(cards) == 1 && f.more {
				a.loadMore(f)
			}
			return
		}
		a.listCard(c, cards[i])
		ui.Divider(c).Background(c.Theme().Border)
		if i >= len(cards)-5 && f.more {
			a.loadMore(f)
		}
	}).Fill().Padding(2, 18, 148, 18)
}

func (a *app) theaterSpotlight(c *ui.Context, k card) {
	b := ui.ButtonBase(c.Key("theater-spotlight:"+k.ID)).FillWidth().Height(188).
		Padding(8, 0, 12, 0).Label(k.Title).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.End).Gap(15).Children(func() {
			a.poster(c, k.Cover, 14).Width(126).Height(168).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Padding(0, 0, 8, 0).Children(func() {
				ui.Text(c, "热播榜 · 本周 NO.1").FontSize(8.5).FontWeight(500).
					LetterSpacing(1.1).TextColor(ui.Hex("#E3A27F")).Font("monospace")
				ui.Text(c, k.Title).Font(displayFont).FontSize(21).FontWeight(600).
					LineHeight(1.15).LetterSpacing(-0.3).MaxLines(2).TextColor(cCream)
				if k.Sub != "" {
					ui.Text(c, k.Sub).FontSize(10.5).TextColor(ui.RGBA(247, 241, 230, 0.58)).SingleLine()
				}
				ui.Row(c).Gap(9).AlignItems(ui.Center).Margin(3, 0, 0, 0).Children(func() {
					ui.Box(c).Size(38, 38).Radius(19).Background(cAccent).Center().Children(func() {
						ui.Box(c).Size(14, 14).Draw(func(p *ui.Painter, r ui.Rect) { iconPlay(p, r, cCream) })
					})
					if k.HeatText != "" {
						ui.Text(c, k.HeatText).FontSize(10).TextColor(ui.RGBA(247, 241, 230, 0.52)).Font("monospace")
					}
				})
			})
		})
		pressedTint(c, b, ui.RGBA(247, 241, 230, 0.06))
	})
	if b.Clicked() {
		a.router.Push("/series/" + k.ID)
	}
}
