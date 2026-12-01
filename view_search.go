package main

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
)

// searchPageNew is the search sheet reached from the top of 首页 and 剧场.
// It keeps the field at the top and lets the results or the hot searches
// scroll under it.
func (a *app) searchPageNew(c *ui.Context, q string) {
	q = strings.TrimSpace(q)
	if q != "" && q != a.routeQuery {
		a.query, a.routeQuery = q, q
	}
	if q == "" {
		a.routeQuery = ""
		if a.query != "" {
			q = strings.TrimSpace(a.query)
		}
	}

	ui.Column(c).Fill().Padding(8, 18, 0, 18).Children(func() {
		ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
			back := ui.ButtonBase(c.Key("search-back")).Size(40, 40).Radius(20).Center().
				Label("返回").Cursor(ui.CursorPointer)
			back.Children(func() {
				ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) { iconBack(p, r, cInk) })
			})
			if back.Clicked() {
				if a.router.CanGoBack() {
					a.router.Back()
				} else {
					a.router.Replace("/discover")
				}
			}
			field := ui.SearchField(c.Key("search-field"), &a.query).
				Placeholder("搜索片名、演员、题材").Label("搜索片名、演员、题材").
				Bind(&a.searchField).Grow(1).Height(44)
			if field.Submitted() {
				a.router.Replace("/search?q=" + url.QueryEscape(strings.TrimSpace(a.query)))
			}
		})
		if q == "" {
			ui.Row(c).FillWidth().Margin(20, 0, 2, 0).Children(func() {
				ui.Text(c, "大家都在搜").Font(displayFont).FontSize(19).FontWeight(600)
				ui.Spacer(c)
				ui.Text(c, "HOT / NOW").FontSize(8.5).FontWeight(500).LetterSpacing(1.3).
					TextColor(cMuted).Font("monospace")
			})
			ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
				a.hotBody(c, "大家都在搜")
			})
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.End).Margin(20, 0, 8, 0).Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				ui.Textf(c, "“%s”", q).FontSize(9).FontWeight(500).LetterSpacing(1).
					TextColor(cMuted).Font("monospace")
				ui.Text(c, "搜索结果").Font(displayFont).FontSize(24).FontWeight(600).LetterSpacing(-0.4)
			})
			ui.Spacer(c)
			ui.Text(c, "SEARCH RESULT").FontSize(8.5).FontWeight(500).LetterSpacing(1.3).
				TextColor(cMuted).Font("monospace")
		})
		f := a.feed("search:"+q, func() *feed {
			f := newFeed(a.searchFetcher(q))
			f.order = orderSeasons
			return f
		})
		cards := f.visibleCards(a.blocked)
		ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			if len(cards) == 0 {
				a.feedState(c, f, "没有找到“"+q+"”相关的短剧，换个词试试")
				return
			}
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).Padding(4, 0, 26, 0).Children(func() {
					w, _ := c.Size()
					cell := (w - 36 - 13) / 2
					ui.Column(c).Gap(20).Children(func() {
						for i := 0; i < len(cards); i += 2 {
							ui.Row(c).Gap(13).Children(func() {
								a.seriesTile(c, cards[i], cell)
								if i+1 < len(cards) {
									a.seriesTile(c, cards[i+1], cell)
								}
							})
						}
					})
					if f.more && len(cards) < 7 {
						a.loadMore(f)
					}
				})
			})
		})
	})
}
