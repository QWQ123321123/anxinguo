package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"anxinguo/internal/appupdate"
)

// defaultUpdateURL is where release builds look for update.json. It is a
// variable so a build can set it without touching the sources:
//
//	GOFLAGS='-ldflags=-X=anxinguo.defaultUpdateURL=https://…/update.json' go tool mygo build -platform android
//
// Empty disables updates; a development build can still keep a URL in
// updater.json.
var defaultUpdateURL = ""

// updateMaxBytes bounds the APK a manifest may point at.
const updateMaxBytes = 200 << 20

// updateManifest is the JSON an HTTPS server publishes for the app.
type updateManifest struct {
	Version     string `json:"version"`
	VersionCode int64  `json:"versionCode"`
	URL         string `json:"url"`
	SHA256      string `json:"sha256"`
	Notes       string `json:"notes"`
}

// updaterState is the update page and check, on the main thread.
type updaterState struct {
	url       string
	lastCheck time.Time
	skipped   string

	checking    bool
	available   bool
	info        updateManifest
	downloading bool
	progress    float64
	path        string
	err         string
	notice      string

	open            bool
	needsPermission bool
	cancel          context.CancelFunc
}

// updaterFile is what updater.json keeps between launches.
type updaterFile struct {
	URL       string    `json:"manifest_url,omitempty"`
	LastCheck time.Time `json:"last_check,omitempty"`
	Skipped   string    `json:"skipped_version,omitempty"`
}

func updaterPath(dir string) string { return filepath.Join(dir, "updater.json") }

func loadUpdater(dir string) *updaterState {
	u := &updaterState{url: defaultUpdateURL}
	if data, err := os.ReadFile(updaterPath(dir)); err == nil {
		var f updaterFile
		if json.Unmarshal(data, &f) == nil {
			if f.URL != "" {
				u.url = f.URL
			}
			u.lastCheck, u.skipped = f.LastCheck, f.Skipped
		}
	}
	return u
}

func (a *app) saveUpdater() {
	u := a.updater
	data, err := json.Marshal(updaterFile{URL: u.url, LastCheck: u.lastCheck, Skipped: u.skipped})
	if err != nil {
		return
	}
	tmp := updaterPath(a.dataDir) + ".tmp"
	if os.WriteFile(tmp, data, 0o600) == nil {
		_ = os.Rename(tmp, updaterPath(a.dataDir))
	}
}

// startUpdateChecks looks for a release ten seconds after launch, so the
// first frame and the catalog are not held up by it.
func (a *app) startUpdateChecks() {
	time.AfterFunc(10*time.Second, func() {
		a.update(func() { a.maybeCheckUpdates() })
	})
}

// maybeCheckUpdates checks at most once a day, and only when a manifest
// URL is configured.
func (a *app) maybeCheckUpdates() {
	u := a.updater
	if strings.TrimSpace(u.url) == "" || u.checking || u.downloading {
		return
	}
	if !u.lastCheck.IsZero() && time.Since(u.lastCheck) < 24*time.Hour {
		return
	}
	a.checkUpdates(false)
}

// checkUpdates reads the manifest and opens the update page when it names a
// newer release. manual shows "already latest" and errors.
func (a *app) checkUpdates(manual bool) {
	u := a.updater
	if u.checking || u.downloading {
		return
	}
	raw := strings.TrimSpace(u.url)
	if raw == "" {
		if manual {
			u.open, u.available = true, false
			u.err = "这个版本没有配置更新服务"
			u.notice = ""
		}
		return
	}
	u.checking, u.err, u.notice, u.available, u.path = true, "", "", false, ""
	if manual {
		u.open = true
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		info, err := fetchUpdate(ctx, raw)
		a.update(func() {
			u.checking = false
			u.lastCheck = time.Now()
			a.saveUpdater()
			if err != nil {
				if manual {
					u.open = true
					u.err = "检查更新失败：" + err.Error()
				} else {
					u.err = "检查更新失败：" + err.Error()
				}
				return
			}
			cur := a.currentVersionCode()
			if info.VersionCode <= 0 {
				info.VersionCode = versionCodeOf(info.Version)
			}
			if info.VersionCode <= cur {
				if manual {
					u.open = true
					u.notice = "已经是最新版本 " + currentVersion()
				}
				return
			}
			if !manual && info.Version == u.skipped {
				return
			}
			u.info, u.available, u.open = *info, true, true
			u.notice, u.err = "", ""
		})
	}()
}

// fetchUpdate reads and validates a manifest.
func fetchUpdate(ctx context.Context, raw string) (*updateManifest, error) {
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("更新清单地址不是 http(s) URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	var info updateManifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return nil, errors.New("更新清单不是有效的 JSON")
	}
	if strings.TrimSpace(info.Version) == "" {
		return nil, errors.New("更新清单缺少版本号")
	}
	if info.VersionCode <= 0 {
		info.VersionCode = versionCodeOf(info.Version)
	}
	if info.VersionCode <= 0 {
		return nil, errors.New("更新清单的版本号无法解析")
	}
	u, err := url.Parse(info.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("更新清单的 APK 地址无效")
	}
	if len(info.SHA256) != 64 {
		return nil, errors.New("更新清单缺少 SHA-256")
	}
	if _, err := hex.DecodeString(info.SHA256); err != nil {
		return nil, errors.New("更新清单的 SHA-256 无效")
	}
	return &info, nil
}

// currentVersion is the packaged version, as the settings show it.
func currentVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "0.2.2"
}

// currentVersionCode is the installed versionCode, from Android when it
// can tell, else from the version name.
func (a *app) currentVersionCode() int64 {
	if inst, err := appupdate.NewInstaller(); err == nil {
		if v, err := inst.VersionCode(); err == nil && v > 0 {
			return v
		}
	}
	return versionCodeOf(mygo.App.Version())
}

// versionCodeOf reads 0.2.1 as 201, the way mygo build numbers versions.
func versionCodeOf(v string) int64 {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return 0
	}
	var n int64
	mul := int64(10000)
	for i := 0; i < len(parts) && i < 3; i++ {
		p, err := strconv.Atoi(parts[i])
		if err != nil || p < 0 {
			return 0
		}
		if i == 2 {
			mul = 1
		}
		n += int64(p) * mul
		if i == 0 {
			mul = 100
		}
	}
	return n
}

// downloadUpdate fetches and verifies the APK, then opens the installer.
func (a *app) downloadUpdate() {
	u := a.updater
	if !u.available || u.downloading {
		return
	}
	if u.path != "" {
		a.installUpdate()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	u.downloading, u.progress, u.err = true, 0, ""
	info := u.info
	go func() {
		path, err := a.fetchAPK(ctx, info, func(p float64) {
			a.update(func() {
				if a.updater == u {
					u.progress = p
				}
			})
		})
		a.update(func() {
			u.downloading = false
			u.cancel = nil
			if err != nil {
				if errors.Is(err, context.Canceled) {
					u.err = "已取消下载"
				} else {
					u.err = "下载失败：" + err.Error()
				}
				return
			}
			u.path = path
			a.installUpdate()
		})
	}()
}

// fetchAPK downloads and checks the APK's SHA-256.
func (a *app) fetchAPK(ctx context.Context, info updateManifest, progress func(float64)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s", resp.Status)
	}
	if resp.ContentLength > updateMaxBytes {
		return "", errors.New("安装包太大")
	}
	dir := filepath.Join(a.cacheDir, "updates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := "an-xin-guo-" + strings.NewReplacer("/", "-", "\\", "-").Replace(info.Version) + ".apk"
	path := filepath.Join(dir, name)
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(tmp)
		}
	}()

	h := sha256.New()
	total := resp.ContentLength
	var n int64
	lastPct := -1
	buf := make([]byte, 64<<10)
	for {
		m, rerr := resp.Body.Read(buf)
		if m > 0 {
			if n+int64(m) > updateMaxBytes {
				return "", errors.New("安装包太大")
			}
			if _, err := f.Write(buf[:m]); err != nil {
				return "", err
			}
			h.Write(buf[:m])
			n += int64(m)
			if total > 0 && progress != nil {
				if pct := int(n * 100 / total); pct != lastPct {
					lastPct = pct
					progress(float64(n) / float64(total))
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if total > 0 && n != total {
		return "", io.ErrUnexpectedEOF
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), info.SHA256) {
		return "", errors.New("安装包校验失败，可能下载不完整")
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	ok = true
	return path, nil
}

// installUpdate asks Android to install the downloaded APK. The system
// installer shows its own confirmation; the app cannot install silently.
func (a *app) installUpdate() {
	u := a.updater
	if u.path == "" {
		return
	}
	inst, err := appupdate.NewInstaller()
	if err != nil {
		u.err = "当前系统不支持应用内安装"
		u.needsPermission = false
		u.open = true
		return
	}
	ok, err := inst.CanInstall()
	if err != nil || !ok {
		u.err = "请允许安心果安装应用，然后回来再点「安装更新」"
		u.needsPermission = true
		u.open = true
		return
	}
	u.needsPermission = false
	if err := inst.Install(u.path); err != nil {
		u.err = "打开安装器失败：" + err.Error()
		u.open = true
		return
	}
	u.open = false
}

// openInstallSettings takes the viewer to the system's page for this app's
// "install unknown apps" permission.
func (a *app) openInstallSettings() {
	inst, err := appupdate.NewInstaller()
	if err != nil {
		a.updater.err = "当前系统不支持应用内安装"
		return
	}
	if err := inst.OpenSettings(); err != nil {
		a.updater.err = "打不开系统设置：" + err.Error()
	}
}

// skipUpdate remembers the version the viewer does not want to be asked
// about again.
func (a *app) skipUpdate() {
	if a.updater.info.Version != "" {
		a.updater.skipped = a.updater.info.Version
		a.saveUpdater()
	}
	a.updater.open = false
}

// updateModal is the update page, over whatever the app shows.
func (a *app) updateModal(c *ui.Context) {
	u := a.updater
	if !u.open {
		return
	}
	t := c.Theme()
	ui.Modal(c, &u.open, func() {
		ui.Column(c).FillWidth().MaxWidth(360).Gap(12).Children(func() {
			if u.available {
				ui.Text(c, "发现新版本 "+u.info.Version).FontSize(17).Bold()
				if u.info.Notes != "" {
					ui.Text(c, u.info.Notes).FontSize(13).TextColor(t.TextMuted).
						LineHeight(1.5).MaxLines(12)
				}
				if u.checking {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Spinner(c).FontSize(16).Label("正在检查")
						ui.Text(c, "正在检查更新…").FontSize(13).TextColor(t.TextMuted)
					})
				}
				if u.downloading {
					ui.Column(c).Gap(4).Children(func() {
						ui.Progress(c, u.progress).Height(4).Label("下载进度")
						ui.Textf(c, "正在下载 %d%%", int(u.progress*100)).FontSize(12).
							TextColor(t.TextMuted)
					})
				}
				if u.err != "" {
					ui.Text(c, u.err).FontSize(12).TextColor(t.Danger)
				}
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					if u.downloading {
						if ui.Button(c, "取消下载").Clicked() && u.cancel != nil {
							u.cancel()
						}
						return
					}
					if u.needsPermission {
						if ui.Button(c, "去设置").Clicked() {
							a.openInstallSettings()
						}
					}
					if ui.Button(c, "稍后").Clicked() {
						u.open = false
					}
					if ui.Button(c, "跳过此版本").Clicked() {
						a.skipUpdate()
					}
					if ui.PrimaryButton(c, "安装更新").Clicked() {
						a.downloadUpdate()
					}
				})
				return
			}
			ui.Text(c, "检查更新").FontSize(17).Bold()
			if u.checking {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c).FontSize(16).Label("正在检查")
					ui.Text(c, "正在检查更新…").FontSize(13).TextColor(t.TextMuted)
				})
			} else if u.err != "" {
				ui.Text(c, u.err).FontSize(13).TextColor(t.Danger)
			} else if u.notice != "" {
				ui.Text(c, u.notice).FontSize(13).TextColor(t.TextMuted)
			} else {
				ui.Text(c, "当前版本 "+currentVersion()).FontSize(13).TextColor(t.TextMuted)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "关闭").Clicked() {
					u.open = false
				}
				if u.err != "" && ui.PrimaryButton(c, "重试").Clicked() {
					a.checkUpdates(true)
				}
			})
		})
	})
}
