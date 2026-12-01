package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

// settingsState is what the settings page edits.
type settingsState struct {
	loaded       bool
	url          string
	token        string
	checking     bool
	err          string
	unsure       bool // saving again saves it all the same
	notice       string
	confirmClear bool
}

// --- 收藏 ---

func (a *app) favoritesPage(c *ui.Context) {
	a.topBar(c, "收藏", true, nil)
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
	a.topBar(c, "最近播放", true, nil)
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
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(2, gridPad, 28, gridPad).Children(func() {
				for _, w := range items {
					a.historyRow(c, w)
					ui.Divider(c).Background(t.Border)
				}
			})
		})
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
	a.topBar(c, "已屏蔽的短剧", true, nil)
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
	if !a.settings.loaded {
		s := loadSignerSettings(a.dataDir)
		a.settings.url, a.settings.token = s.URL, s.Token
		a.settings.loaded = true
	}
	a.topBar(c, "设置", true, nil)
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

				mobile.Section(c, "签名服务", func() {
					ui.Column(c).Padding(14, 14, 14, 14).Gap(8).Children(func() {
						ui.Text(c, "红果改了签名校验时，内置签名可能暂时播不了。这时安心果会改用你部署的 openhongguo-signer 签名服务取播放地址，其他请求不经过它。不需要时留空。").
							FontSize(12).TextColor(t.TextMuted).LineHeight(1.5)
						ui.Text(c, "地址").FontSize(12).TextColor(t.TextMuted)
						if ui.TextInput(c.Key("signer-url"), &a.settings.url).
							Placeholder("https://signer.example.com").Changed() {
							a.settings.err, a.settings.unsure = "", false
						}
						ui.Text(c, "Token").FontSize(12).TextColor(t.TextMuted)
						if ui.TextInput(c.Key("signer-token"), &a.settings.token).
							Password().Placeholder("签名服务没有设 token 时留空").Changed() {
							a.settings.err, a.settings.unsure = "", false
						}
						if a.settings.err != "" {
							ui.Text(c, a.settings.err).FontSize(12).TextColor(t.Danger)
						}
						if a.settings.notice != "" {
							ui.Text(c, a.settings.notice).FontSize(12).TextColor(brand)
						}
						ui.Row(c).Justify(ui.End).Children(func() {
							label := "保存"
							switch {
							case a.settings.checking:
								label = "正在检查…"
							case a.settings.unsure:
								label = "仍然保存"
							}
							if ui.PrimaryButton(c.Key("save-signer"), label).
								Disabled(a.settings.checking).Clicked() {
								a.saveSigner()
							}
						})
					})
				})

				mobile.Section(c, "应用更新", func() {
					mobile.ListRow(c.Key("version"), mobile.RowOptions{
						Title:    "当前版本",
						Subtitle: currentVersion(),
					})
					ui.Column(c).Padding(14, 14, 14, 14).Gap(8).Children(func() {
						ui.Text(c, "更新清单地址").FontSize(12).TextColor(t.TextMuted)
						if ui.TextInput(c.Key("update-url"), &a.updater.url).
							Placeholder("https://example.com/anxinguo/update.json").Changed() {
							a.saveUpdater()
						}
						ui.Text(c, "留空则不自动检查。清单和 APK 都应放在 HTTPS 上；更新包必须用同一个签名密钥。").
							FontSize(11).TextColor(t.TextMuted).LineHeight(1.4)
						if a.updater.err != "" {
							ui.Text(c, a.updater.err).FontSize(12).TextColor(t.Danger)
						} else if a.updater.notice != "" {
							ui.Text(c, a.updater.notice).FontSize(12).TextColor(t.TextMuted)
						}
						ui.Row(c).Justify(ui.End).Children(func() {
							if ui.PrimaryButton(c.Key("check-update"), "检查更新").Clicked() {
								a.checkUpdates(true)
							}
						})
					})
				})

				mobile.Section(c, "关于", func() {
					mobile.ListRow(c.Key("about"), mobile.RowOptions{
						Title:    "安心果",
						Subtitle: "0.1.0 · 无广告、不烧心",
					})
					mobile.ListRow(c.Key("source"), mobile.RowOptions{
						Title:    "开源项目",
						Subtitle: "MyGo · openhongguo · 开心果",
					})
				})
				ui.Text(c, "安心果是学习和研究项目，与红果短剧及其运营方无关。内容版权归原权利人所有。").
					FontSize(11).TextColor(t.TextMuted).LineHeight(1.5)
			})
		})
	})
	ui.Modal(c, &a.settings.confirmClear, func() {
		ui.Column(c).Width(300).Gap(12).Children(func() {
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

func (a *app) saveSigner() {
	s := signerSettings{URL: strings.TrimSpace(a.settings.url), Token: strings.TrimSpace(a.settings.token)}
	if s.URL == "" {
		s.Token = ""
	}
	if msg := checkSignerURL(s.URL); msg != "" {
		a.settings.err = msg
		return
	}
	a.settings.notice = ""
	if s.URL == "" || a.settings.unsure {
		a.applySigner(s)
		return
	}
	if a.client == nil {
		a.settings.err = "客户端还没准备好"
		return
	}
	a.settings.checking, a.settings.err = true, ""
	go func() {
		ctx, cancel := contextTimeout(20 * time.Second)
		defer cancel()
		err := probeSigner(ctx, s.URL, s.Token)
		a.update(func() {
			a.settings.checking = false
			if err != nil {
				a.settings.err, a.settings.unsure = err.Error(), true
				return
			}
			a.applySigner(s)
		})
	}()
}

func (a *app) applySigner(s signerSettings) {
	if err := saveSignerSettings(a.dataDir, s); err != nil {
		a.settings.err = "保存失败：" + err.Error()
		return
	}
	if a.client != nil {
		if err := a.client.setSigner(s.URL, s.Token); err != nil {
			a.settings.err = "签名服务的地址用不了：" + err.Error()
			return
		}
	}
	a.settings.err, a.settings.unsure = "", false
	a.settings.notice = "已保存"
}

func (a *app) clearCache() {
	a.covers.clearMemory()
	go func() {
		_ = os.RemoveAll(filepath.Join(a.cacheDir, "covers"))
		_ = os.RemoveAll(filepath.Join(a.cacheDir, "episodes"))
		a.update(func() {
			a.settings.notice = "缓存已清理"
			for id := range a.prepares {
				delete(a.prepares, id)
			}
			for id := range a.sources {
				delete(a.sources, id)
			}
		})
	}()
}
