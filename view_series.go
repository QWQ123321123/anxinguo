package main

import (
	"fmt"
	"strings"

	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

const episodesPerPart = 30

// 详情页的深色暖调，取自红果短剧的详情页：一杯热茶的颜色，而不是白底。
var (
	detailBg    = ui.Hex("#140D09")
	detailTop   = ui.Hex("#3B2415")
	detailCream = ui.Hex("#F4EBE1")
	detailInk   = ui.Hex("#1A110B")
	detailTheme = func() *ui.Theme {
		t := *ui.DarkTheme()
		t.Background = detailBg
		t.Surface = ui.Hex("#241A13")
		t.SurfaceHover = ui.Hex("#2F2118")
		t.SurfacePressed = ui.Hex("#3A291D")
		t.Border = ui.RGBA(255, 255, 255, 0.08)
		t.Text = ui.Hex("#F7EFE6")
		t.TextMuted = ui.Hex("#B9A795")
		t.Accent = ui.Hex("#C58C4E")
		t.AccentHover = ui.Hex("#D39C5C")
		t.AccentPressed = ui.Hex("#B57C3F")
		t.AccentText = detailInk
		return &t
	}()
)

func (a *app) seriesView(c *ui.Context, id string) {
	sp := a.seriesPage(id)
	dark := *detailTheme
	ui.Themed(c, &dark).Fill().LinearGradient(ui.LinearGradient{
		From: detailTop, To: detailBg, Angle: 180, Start: 0, End: 0.55,
	}).Children(func() {
		ui.Box(c).Fill().Children(func() {
			switch {
			case sp.series == nil && sp.err != nil:
				a.seriesError(c, sp)
			case sp.series == nil:
				ui.Column(c).Fill().Center().Children(func() {
					ui.Spinner(c).FontSize(20).TextColor(ui.RGBA(255, 255, 255, 0.85)).Label("正在加载")
				})
			default:
				a.seriesBody(c, sp)
			}
			a.seriesTopBar(c, sp)
			if sp.series != nil {
				a.seriesMoreSheet(c, sp)
			}
		})
	})
}

func (a *app) seriesError(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(28).Center().Gap(12).Children(func() {
		ui.Text(c, "加载失败").FontSize(16).Bold()
		ui.Text(c, friendly(sp.err)).FontSize(13).TextColor(t.TextMuted).
			TextAlign(ui.Center).MaxWidth(320)
		if ui.PrimaryButton(c.Key("series-retry"), "重试").Clicked() {
			a.loadSeries(sp)
		}
	})
}

func (a *app) seriesTopBar(c *ui.Context, sp *seriesPage) {
	ui.Row(c).Absolute().Top(6).Left(10).Right(10).AlignItems(ui.Center).Children(func() {
		if a.seriesRoundButton(c, "series-back", "返回", iconBack).Clicked() {
			if a.router.CanGoBack() {
				a.router.Back()
				return
			}
			a.router.Replace("/discover")
		}
		ui.Spacer(c)
		if sp.series != nil {
			if a.seriesRoundButton(c, "series-more", "更多", iconMore).Clicked() {
				sp.moreOpen = true
			}
		}
	})
}

func (a *app) seriesRoundButton(c *ui.Context, key, label string, draw func(*ui.Painter, ui.Rect, ui.Color)) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(38, 38).Radius(19).Center().Label(label).Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b.Background(ui.RGBA(0, 0, 0, 0.46))
	case b.Hovered():
		b.Background(ui.RGBA(0, 0, 0, 0.36))
	default:
		b.Background(ui.RGBA(0, 0, 0, 0.28))
	}
	b.Children(func() {
		ui.Box(c).Size(20, 20).Draw(func(p *ui.Painter, r ui.Rect) {
			draw(p, r, ui.RGBA(255, 255, 255, 0.94))
		})
	})
	return b
}

func (a *app) seriesMoreSheet(c *ui.Context, sp *seriesPage) {
	s := sp.series
	saved := a.favs.has(sp.id)
	mobile.ActionSheet(c, &sp.moreOpen, mobile.ActionSheetOptions{Title: s.Title},
		mobile.Action{Label: favLabel(saved) + "这部剧", OnTap: func() { a.toggleFavorite(sp) }},
		mobile.Action{Label: "屏蔽这部剧", Destructive: true, OnTap: func() {
			k := summaryCard(s.SeriesSummary)
			k.ID = sp.id
			a.blocked.add(k)
		}},
		mobile.Action{Label: "设置", OnTap: func() { a.router.Push("/settings") }},
	)
}

func (a *app) toggleFavorite(sp *seriesPage) {
	k := summaryCard(sp.series.SeriesSummary)
	k.ID = sp.id
	a.favs.toggle(favOf(k))
}

func (a *app) seriesBody(c *ui.Context, sp *seriesPage) {
	if sp.tab == 1 {
		a.loadRecommend(sp)
	}
	ui.Column(c).Fill().Children(func() {
		ui.Scroll(c).Grow(1).Basis(0).Children(func() {
			ui.Column(c).Padding(58, 20, 24, 20).Children(func() {
				a.seriesHero(c, sp)
				a.seasonPicker(c, sp)
				a.seriesTabs(c, sp)
				if sp.tab == 1 {
					a.seriesRecs(c, sp)
				} else {
					a.seriesInfo(c, sp)
				}
			})
		})
		a.seriesActions(c, sp)
	})
}

// seriesHero is the poster beside the title, the update state and the
// tags, as 红果 lays a series out.
func (a *app) seriesHero(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	s := sp.series
	ui.Row(c).Gap(14).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Size(112, 149).Shrink(0).Radius(10).Clip().Children(func() {
			a.poster(c, s.CoverURL, 10).Fill()
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(7).Children(func() {
			ui.Text(c, s.Title).FontSize(22).Bold().MaxLines(2).LetterSpacing(-0.2)
			ui.Text(c, seriesMeta(s)).FontSize(12).TextColor(t.TextMuted).MaxLines(2)
			if tags := seriesTags(s); len(tags) > 0 {
				ui.Row(c).Wrap().Gap(6).Children(func() {
					for _, tag := range tags {
						ui.Text(c, tag+" ›").FontSize(11).TextColor(t.Text.Alpha(0.86)).
							Padding(4, 9).Radius(6).Background(ui.RGBA(255, 255, 255, 0.07)).SingleLine()
					}
				})
			}
		})
	})
}

func (a *app) seriesTabs(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	labels := []string{"基本信息", "猜你喜欢"}
	ui.Row(c).Height(46).Gap(26).Padding(8, 0, 0, 0).Children(func() {
		for i, label := range labels {
			on := sp.tab == i
			color, weight := t.TextMuted, 500
			if on {
				color, weight = t.Text, 600
			}
			b := ui.ButtonBase(c.Key(fmt.Sprintf("series-tab-%d", i))).
				Height(46).Padding(0, 0).Label(label).Cursor(ui.CursorPointer)
			b.Children(func() {
				ui.Text(c, label).FontSize(15).FontWeight(weight).TextColor(color)
			})
			if b.Clicked() && !on {
				sp.tab = i
			}
		}
	})
}

func (a *app) seriesInfo(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	s := sp.series
	ui.Column(c).Gap(14).Padding(10, 0, 0, 0).Children(func() {
		if s.Description != "" {
			ui.Column(c).Gap(4).Children(func() {
				long := len([]rune(s.Description)) > 120
				text := ui.Text(c, s.Description).FontSize(13).LineHeight(1.7).
					TextColor(t.Text.Alpha(0.87)).Selectable()
				if long && !sp.expanded {
					text.MaxLines(5)
				}
				if long {
					ui.Row(c).Justify(ui.End).Children(func() {
						label := "展开"
						if sp.expanded {
							label = "收起"
						}
						b := ui.ButtonBase(c.Key("series-desc")).Padding(0).Label(label).Cursor(ui.CursorPointer)
						b.Children(func() {
							ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(t.Accent)
						})
						if b.Clicked() {
							sp.expanded = !sp.expanded
						}
					})
				}
			})
		}
		a.episodeSection(c, sp)
	})
}

func (a *app) episodeSection(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	s := sp.series
	if len(sp.episodes) == 0 {
		ui.Text(c, "暂时没有可看的剧集").FontSize(13).TextColor(t.TextMuted)
		return
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(12, 0, 0, 0).Children(func() {
		ui.Text(c, "剧集").FontSize(17).Bold()
		ui.Spacer(c)
		ui.Textf(c, "%s · 共 %d 集", episodesLabel(s), len(sp.episodes)).
			FontSize(12).TextColor(t.TextMuted)
	})
	a.partPicker(c, sp)
	lo, hi := a.partRange(sp)
	w, _ := c.Size()
	width := (w - 2*20 - 4*8) / 5
	w0, _ := a.hist.get(sp.id)
	cur := w0.Episode
	ui.Row(c).Wrap().Gap(8).Children(func() {
		for _, e := range sp.episodes[lo:hi] {
			watched, progress := w0.episodeState(e.Number)
			if a.episodeChip(c, e, e.Number == cur, watched, progress, width, t).Clicked() && e.Playable {
				a.play(sp.id, e.Number, w0.episodeStart(e.Number))
			}
		}
	})
}

func (a *app) seriesRecs(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	switch {
	case sp.recLoading || (sp.rec == nil && sp.recErr == nil):
		ui.Column(c).FillWidth().Padding(32).Center().Children(func() {
			ui.Spinner(c).FontSize(18).TextColor(t.TextMuted).Label("正在加载")
		})
	case sp.recErr != nil:
		ui.Column(c).FillWidth().Padding(24).Center().Gap(8).Children(func() {
			ui.Text(c, "推荐加载失败").FontSize(13).TextColor(t.TextMuted)
			if ui.Button(c.Key("rec-retry"), "重试").Clicked() {
				sp.recErr = nil
				a.loadRecommend(sp)
			}
		})
	case len(sp.rec) == 0:
		ui.Text(c, "暂时没有推荐").FontSize(13).TextColor(t.TextMuted).Padding(24, 0, 0, 0)
	default:
		w, _ := c.Size()
		cw := (w - 2*20 - 10) / 2
		rowH := cw*4/3 + 52
		ui.Row(c).Wrap().Gap(10).Padding(10, 0, 0, 0).Children(func() {
			for _, s := range sp.rec {
				ui.Box(c).Width(cw).Height(rowH).Children(func() {
					a.cardCell(c, summaryCard(s))
				})
			}
		})
	}
}

// seriesActions is the floating bar at the foot: 收藏 and 继续播放, as
// 红果 keeps them over the page.
func (a *app) seriesActions(c *ui.Context, sp *seriesPage) {
	t := c.Theme()
	ui.Column(c).FillWidth().Shrink(0).Background(detailBg).Children(func() {
		ui.Divider(c).Background(t.Border)
		ui.Row(c).Padding(10, 16, 10, 16).Gap(10).Children(func() {
			saved := a.favs.has(sp.id)
			label := "收藏"
			if saved {
				label = "已收藏"
			}
			fav := ui.ButtonBase(c.Key("series-fav-action")).Grow(1).Height(46).Radius(12).
				Background(detailCream).Cursor(ui.CursorPointer).Label(favLabel(saved) + "这部剧")
			fav.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, r ui.Rect) {
						if saved {
							iconStarOn(p, r, detailInk)
						} else {
							iconStarOff(p, r, detailInk)
						}
					})
					ui.Text(c, label).FontSize(14).FontWeight(600).TextColor(detailInk)
				})
			})
			if fav.Clicked() {
				a.toggleFavorite(sp)
			}
			if len(sp.episodes) > 0 {
				id, n, start, playLabel := a.resumePoint(sp)
				play := ui.ButtonBase(c.Key("series-play-action")).Grow(1.15).Height(46).Radius(12).
					Background(t.Accent).Cursor(ui.CursorPointer).Label(playLabel)
				play.Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(15, 15).Draw(func(p *ui.Painter, r ui.Rect) {
							iconPlay(p, r, t.AccentText)
						})
						ui.Text(c, playLabel).FontSize(14).FontWeight(600).TextColor(t.AccentText).SingleLine()
					})
				})
				if play.Clicked() {
					a.play(id, n, start)
				}
			}
		})
	})
}

// seriesMeta is the line under the title: update state and heat.
func seriesMeta(s *model.Series) string {
	var parts []string
	if s.EpisodeCount > 0 {
		parts = append(parts, episodesLabel(s))
	}
	if s.Heat > 0 {
		parts = append(parts, "红果热度值 "+heat(s.Heat))
	}
	return strings.Join(parts, "  ·  ")
}

// seriesTags are the pills under the meta: category, kind and status.
func seriesTags(s *model.Series) []string {
	var out []string
	seen := map[string]bool{}
	add := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			return
		}
		seen[t] = true
		out = append(out, t)
	}
	for _, r := range s.Rows {
		if r.Kind == model.InfoCategory {
			add(r.Text)
			break
		}
	}
	switch s.ContentType {
	case model.ContentMotionComic:
		add("漫剧")
	case model.ContentMovie:
		add("电影")
	default:
		add("短剧")
	}
	if s.Status == model.SeriesUpdating {
		add("更新中")
	} else {
		add("已完结")
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

// seasonPicker shows the seasons of a series in several, this one chosen.
func (a *app) seasonPicker(c *ui.Context, sp *seriesPage) {
	if len(sp.seasons) < 2 {
		return
	}
	t := c.Theme()
	ui.ScrollHorizontal(c).FillWidth().Scrollbars(false).Padding(8, 0, 0, 0).Children(func() {
		ui.Row(c).Gap(6).Children(func() {
			for _, se := range sp.seasons {
				if se.EpisodeCount == 0 {
					ui.Text(c.Key("season:"+se.SeriesID), seasonLabel(se)).FontSize(13).FontWeight(500).
						Padding(6, 12).TextColor(t.TextMuted.Alpha(0.6)).Tooltip("即将上线").SingleLine()
					continue
				}
				if a.chip(c, "season:"+se.SeriesID, seasonLabel(se), se.SeriesID == sp.id) {
					a.router.Replace("/series/" + se.SeriesID)
				}
			}
		})
	})
}

// partPicker chooses which group of episodes shows, for long series.
func (a *app) partPicker(c *ui.Context, sp *seriesPage) {
	n := len(sp.episodes)
	if n <= episodesPerPart {
		return
	}
	var labels []string
	for lo := 0; lo < n; lo += episodesPerPart {
		labels = append(labels, fmt.Sprintf("%d-%d", lo+1, min(n, lo+episodesPerPart)))
	}
	if len(labels) <= 4 {
		ui.Segmented(c.Key("parts"), &sp.part, labels...)
		return
	}
	chosen := labels[min(sp.part, len(labels)-1)]
	ui.Select(c.Key("parts"), &chosen, labels).Width(120)
	for i, l := range labels {
		if l == chosen {
			sp.part = i
		}
	}
}

func (a *app) partRange(sp *seriesPage) (int, int) {
	n := len(sp.episodes)
	part := min(sp.part, max(0, (n-1)/episodesPerPart))
	return part * episodesPerPart, min(n, (part+1)*episodesPerPart)
}

// episodeChip is an episode's number to click, filled while it is the one
// the viewer is on. Watched episodes carry a check; a partly watched one a
// line at the bottom.
func (a *app) episodeChip(c *ui.Context, e model.Episode, current, watched bool, progress float64, width float32, t *ui.Theme) ui.Element {
	b := ui.ButtonBase(c.Key(e.ID)).Size(width, 38).Radius(9).Center().Label(fmt.Sprintf("第 %d 集", e.Number))
	switch {
	case current:
		b.Background(t.Accent).TextColor(t.AccentText)
	case watched:
		b.Background(t.Accent.Alpha(0.12))
	case b.Hovered() && e.Playable:
		b.Background(t.Text.Alpha(0.12))
	default:
		b.Background(t.Text.Alpha(0.06))
	}
	if e.Playable {
		b.Cursor(ui.CursorPointer)
	} else {
		b.Opacity(0.45).Tooltip("这一集需要登录")
	}
	switch {
	case watched:
		b.Tooltip("已看完")
	case progress > 0:
		b.Tooltip(fmt.Sprintf("看至 %d%%", int(progress*100)))
	}
	b.Children(func() {
		if e.Playable {
			ui.Textf(c, "%d", e.Number).FontSize(14).FontWeight(500).FontFeatures("tnum")
		} else {
			ui.Box(c).Size(13, 13).Draw(func(p *ui.Painter, r ui.Rect) { iconLock(p, r, t.TextMuted) })
		}
		if watched {
			color := t.Accent
			if current {
				color = t.AccentText
			}
			ui.Box(c).Absolute().Top(3).Right(4).Size(9, 9).Draw(func(p *ui.Painter, r ui.Rect) {
				iconCheck(p, r, color)
			})
		} else if progress > 0 {
			track, fill := t.Text.Alpha(0.18), t.Accent
			if current {
				track, fill = t.AccentText.Alpha(0.3), t.AccentText
			}
			ui.Box(c).Absolute().Left(7).Right(7).Bottom(4).Height(2).Radius(1).Background(track)
			ui.Box(c).Absolute().Left(7).Bottom(4).Height(2).Radius(1).
				Width((width - 14) * float32(progress)).Background(fill)
		}
	})
	return b
}
