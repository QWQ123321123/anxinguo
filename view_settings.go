package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// settingsState is what the settings page asks before clearing the cache.
type settingsState struct {
	confirmClear bool
}

// --- 收藏 ---

func (a *app) favoritesPage(c *ui.Context) {
	a.pageBar(c, "收藏")
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		a.favFeedFor()
		if len(a.favs.list) == 0 {
			t := c.Theme()
			ui.Column(c).Fill().Padding(24).Center().Gap(12).Children(func() {
				ui.Text(c, "还没有收藏").FontSize(17).FontWeight(600)
				ui.Text(c, "在剧集页点「收藏」，想看的就存下来。").FontSize(13).
					TextColor(t.TextMuted).TextAlign(ui.Center)
				if ui.PrimaryButton(c.Key("go-discover"), "去发现").Clicked() {
					a.router.Push("/discover")
				}
			})
			return
		}
		a.cardGridMode(c, a.favFeed, "还没有收藏", false)
	})
}

// favFeedFor rebuilds the favorites' grid when the list changed.
func (a *app) favFeedFor() {
	if a.favFeed == nil || a.favRev != a.favs.rev {
		f := newFeed(nil)
		f.started = true
		if a.favFeed != nil {
			f.grid = a.favFeed.grid // stay where the viewer scrolled to
		}
		f.add(page{cards: a.favs.cards()})
		a.favFeed, a.favRev = f, a.favs.rev
	}
}

// --- 最近播放 ---

func (a *app) historyPage(c *ui.Context) {
	t := c.Theme()
	a.pageBar(c, "最近播放")
	ui.Row(c).Padding(2, gridPad, 6, gridPad).Gap(4).Children(func() {
		for _, f := range []struct{ id, label string }{
			{"", "全部"}, {"want", "想看"}, {"watching", "正在看"}, {"done", "已看完"},
		} {
			if a.chip(c, "recent:"+f.id, f.label, a.recentFilter == f.id) {
				a.recentFilter = f.id
			}
		}
	})
	items := a.hist.filtered(a.recentFilter)
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		if len(items) == 0 {
			ui.Column(c).Fill().Padding(24).Center().Children(func() {
				ui.Text(c, "还没有这样的剧").FontSize(14).TextColor(t.TextMuted)
			})
			return
		}
		a.historyList.Key = func(i int) any { return items[i].SeriesID }
		ui.List(c, &a.historyList, len(items), func(i int) {
			a.historyRow(c, items[i])
			ui.Divider(c).Background(t.Border)
		}).Fill().Padding(2, gridPad, 28, gridPad)
	})
}

func (a *app) historyRow(c *ui.Context, w watch) {
	t := c.Theme()
	sub := historySub(w)
	trailing := ""
	switch w.status() {
	case "done":
		trailing = "看完"
	case "want":
		trailing = "想看"
	default:
		trailing = fmt.Sprintf("%d%%", historyPercent(w))
	}
	row := mobile.ListRow(c.Key(w.SeriesID), mobile.RowOptions{
		Title:    w.Title,
		Subtitle: sub,
		Leading:  func() { a.poster(c, w.Cover, 8).Size(44, 58) },
		Trailing: func() {
			ui.Text(c, trailing).FontSize(11).TextColor(t.TextMuted).FontFeatures("tnum")
		},
	})
	if row.Clicked() {
		if w.Episode > 0 && !w.Done {
			// Back where the viewer was, as 最近播放 promises.
			a.play(w.SeriesID, w.Episode, max(0, w.Position-3))
			return
		}
		a.router.Push("/series/" + w.SeriesID)
	}
}

func historySub(w watch) string {
	if w.Episode <= 0 {
		return "还没有开始看"
	}
	if w.Finished || w.Done {
		return fmt.Sprintf("第 %d 集 · 已看完", w.Episode)
	}
	if w.Duration > 0 {
		return fmt.Sprintf("第 %d 集 · 看到 %s", w.Episode, formatTime(time.Duration(w.Position*float64(time.Second))))
	}
	return fmt.Sprintf("第 %d 集", w.Episode)
}

func historyPercent(w watch) int {
	if w.Done {
		return 100
	}
	if w.Duration <= 0 {
		return 0
	}
	p := int(w.Position / w.Duration * 100)
	return min(100, max(0, p))
}

// --- 已屏蔽 ---

func (a *app) blockedPage(c *ui.Context) {
	t := c.Theme()
	a.pageBar(c, "已屏蔽的短剧")
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		if len(a.blocked.list) == 0 {
			ui.Column(c).Fill().Padding(24).Center().Children(func() {
				ui.Text(c, "还没有屏蔽的短剧").FontSize(14).TextColor(t.TextMuted)
			})
			return
		}
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(2, gridPad, 28, gridPad).Children(func() {
				for _, k := range a.blocked.list {
					row := ui.Row(c.Key(k.ID)).FillWidth().MinHeight(52).AlignItems(ui.Center).
						Padding(8, 12).Gap(12)
					row.Children(func() {
						title := k.Title
						if title == "" {
							title = k.ID
						}
						ui.Text(c, title).Grow(1).MinWidth(0).SingleLine()
						if ui.Button(c.Key("unblock:"+k.ID), "解除").Clicked() {
							a.blocked.remove(k.ID)
						}
					})
					ui.Divider(c).Background(t.Border)
				}
			})
		})
	})
}

// --- 设置 ---

func (a *app) settingsPage(c *ui.Context) {
	t := c.Theme()
	a.pageBar(c, "设置")
	ui.Box(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Gap(18).Padding(4, gridPad, 32, gridPad).Children(func() {
				mobile.Section(c, "播放", func() {
					mobile.ListRow(c.Key("dm-row"), mobile.RowOptions{
						Title:    "弹幕",
						Subtitle: "播放时显示其他观众的弹幕",
						Trailing: func() {
							sw := mobile.Switch(c.Key("dm-switch"), &a.danmakuOn)
							if sw.Changed() {
								a.setDanmaku(a.danmakuOn)
							}
						},
					})
					mobile.ListRow(c.Key("cache-row"), mobile.RowOptions{
						Title:      "清理缓存",
						Subtitle:   "封面和已下载的剧集",
						Disclosure: true,
					}).OnClick(func() { a.settings.confirmClear = true })
				})

				mobile.Section(c, "应用更新", func() {
					mobile.ListRow(c.Key("version"), mobile.RowOptions{
						Title:    "当前版本",
						Subtitle: currentVersion(),
					})
					sub := ""
					if a.updater.err != "" {
						sub = a.updater.err
					} else if a.updater.notice != "" {
						sub = a.updater.notice
					}
					row := mobile.ListRow(c.Key("check-update"), mobile.RowOptions{
						Title:    "检查更新",
						Subtitle: sub,
						Trailing: func() {
							ui.Box(c).Size(14, 14).Draw(func(p *ui.Painter, r ui.Rect) { iconChevron(p, r, t.TextMuted) })
						},
					})
					if row.Clicked() {
						a.checkUpdates(true)
					}
				})

				mobile.Section(c, "关于", func() {
					mobile.ListRow(c.Key("about"), mobile.RowOptions{
						Title:    "安心果",
						Subtitle: currentVersion() + " · 无广告、不烧心",
					})
				})
				ui.Text(c, "开源学习项目，与红果短剧无关。").
					FontSize(11).TextColor(t.TextMuted).LineHeight(1.5)
			})
		})
	})
	ui.Modal(c, &a.settings.confirmClear, func() {
		ui.Column(c).FillWidth().MaxWidth(300).Gap(12).Children(func() {
			ui.Text(c, "清理缓存？").FontSize(17).Bold()
			ui.Text(c, "封面和已经下载的剧集会删除，下次播放时重新下载。收藏和观看记录不受影响。").
				FontSize(13).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.settings.confirmClear = false
				}
				if ui.PrimaryButton(c, "清理").Clicked() {
					a.settings.confirmClear = false
					a.clearCache()
				}
			})
		})
	})
}

func (a *app) clearCache() {
	a.covers.clearMemory()
	go func() {
		_ = os.RemoveAll(filepath.Join(a.cacheDir, "covers"))
		_ = os.RemoveAll(filepath.Join(a.cacheDir, "episodes"))
		a.update(func() {
			for id := range a.prepares {
				delete(a.prepares, id)
			}
			for id := range a.sources {
				delete(a.sources, id)
			}
		})
	}()
}
