package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/ui"
)

// 弹幕 are the lines other viewers left on an episode, which fly across the
// picture as it plays. The service hands them out a window of play time at
// a time, so the app reads the whole episode while it downloads, then flies
// each line at its time with the video's clock.

const (
	danmakuRepeat   = 20_000 // ms within which the same line shows once
	danmakuMaxRunes = 40     // longer lines are cut, with an ellipsis
	danmakuTracks   = 3      // episodes whose lines stay in memory
	danmakuOffFile  = "danmaku-off"

	dmFlight = int64(8_000) // ms a line takes to cross the picture
	dmGap    = float32(28)  // px between two lines of a lane
	dmLanes  = 5            // lanes in the upper part of the picture
	dmFont   = float32(15)
	dmLineH  = float32(26)
)

// bullet is a line the picture flies: when it shows, in ms of play time,
// what it says, and the lane it flies in.
type bullet struct {
	at    int64
	text  string
	lane  int
	width float32
}

// danmakuTrack is what the app has read of an episode's 弹幕. It belongs
// to the main thread.
type danmakuTrack struct {
	seriesID, epID string
	lines          []bullet
	ids            map[string]bool
	kept           map[string][]int64

	loading bool
	loaded  bool
	err     error
}

func newDanmakuTrack(seriesID, epID string) *danmakuTrack {
	return &danmakuTrack{seriesID: seriesID, epID: epID, ids: map[string]bool{}, kept: map[string][]int64{}}
}

// danmakuEmoji are the service's emoji codes, as the system's emoji. Codes
// not here show as they are.
var danmakuEmoji = map[string]string{
	"[笑哭]": "😂", "[赞]": "👍", "[鼓掌]": "👏", "[送花]": "💐", "[偷笑]": "🤭",
	"[捂脸]": "🤦", "[爱慕]": "🥰", "[爽]": "😎", "[爱心]": "❤️", "[奸笑]": "😏",
	"[没看够]": "🥺", "[笑]": "😄", "[大笑]": "😆", "[微笑]": "🙂", "[快哭了]": "🥹",
	"[害羞]": "😊", "[怒]": "😠", "[哭]": "😭", "[流泪]": "😭", "[呲牙]": "😁",
	"[色]": "😍", "[可怜]": "🥺", "[吃瓜]": "🍉", "[强]": "👍", "[抱拳]": "🙏",
	"[比心]": "💕", "[玫瑰]": "🌹", "[惊讶]": "😮", "[震惊]": "😱", "[生气]": "😠",
	"[疑问]": "❓", "[再见]": "👋", "[OK]": "👌", "[胜利]": "✌️", "[握手]": "🤝",
	"[加油]": "💪", "[飞吻]": "😘", "[亲亲]": "😚", "[擦汗]": "😅", "[尬笑]": "😅",
	"[憨笑]": "😄", "[难过]": "😞", "[委屈]": "🥺", "[发怒]": "😡", "[愤怒]": "😡",
	"[心碎]": "💔", "[火]": "🔥", "[666]": "666", "[灵机一动]": "💡", "[泣不成声]": "😭",
}

// cleanDanmaku is a line as it shows: one line of plain text, emoji codes
// made emoji, cut when long. It is empty for a line with nothing to show.
func cleanDanmaku(s string) string {
	if strings.Contains(s, "[") {
		s = replaceEmoji(s)
	}
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case r == utf8.RuneError:
			continue
		case unicode.IsSpace(r) || unicode.IsControl(r):
			space = b.Len() > 0
			continue
		case unicode.Is(unicode.Cf, r) && r != '\u200d':
			// Direction overrides and other invisibles, but not the
			// joiner inside emoji.
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	out := b.String()
	if utf8.RuneCountInString(out) > danmakuMaxRunes {
		out = string([]rune(out)[:danmakuMaxRunes-1]) + "…"
	}
	return out
}

func replaceEmoji(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '[')
		if i < 0 {
			break
		}
		j := strings.IndexByte(s[i:], ']')
		if j < 0 {
			break
		}
		code := s[i : i+j+1]
		b.WriteString(s[:i])
		if e, ok := danmakuEmoji[code]; ok {
			b.WriteString(e)
		} else {
			b.WriteString(code)
		}
		s = s[i+j+1:]
	}
	b.WriteString(s)
	return b.String()
}

// danmakuOn reports whether 弹幕 show: they do unless they were turned off
// on this phone.
func danmakuOn(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, danmakuOffFile))
	return err != nil
}

// setDanmaku shows or hides 弹幕, here and on later launches.
func (a *app) setDanmaku(on bool) {
	a.danmakuOn = on
	path := filepath.Join(a.dataDir, danmakuOffFile)
	if on {
		_ = os.Remove(path)
		if p := a.player; p != nil && p.epID != "" {
			a.loadDanmaku(p.seriesID, p.epID)
		}
	} else {
		_ = os.WriteFile(path, []byte("1"), 0o644)
	}
}

// danmakuTrack is episode epID's track, made the first time it is asked
// for. Only the last few episodes keep theirs.
func (a *app) danmakuTrack(seriesID, epID string) *danmakuTrack {
	if tr := a.danmaku[epID]; tr != nil {
		return tr
	}
	tr := newDanmakuTrack(seriesID, epID)
	a.danmaku[epID] = tr
	a.danmakuOrder = append(a.danmakuOrder, epID)
	for len(a.danmakuOrder) > danmakuTracks {
		delete(a.danmaku, a.danmakuOrder[0])
		a.danmakuOrder = a.danmakuOrder[1:]
	}
	return tr
}

// loadDanmaku reads the whole episode's 弹幕, a window at a time, while the
// episode downloads. Failures are not fatal: the picture plays without.
func (a *app) loadDanmaku(seriesID, epID string) {
	tr := a.danmakuTrack(seriesID, epID)
	if tr.loading || tr.loaded {
		return
	}
	list := a.listDanmaku
	if list == nil && a.client != nil {
		list = a.client.ListDanmaku
	}
	if list == nil {
		return
	}
	tr.loading, tr.err = true, nil
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		var all []model.Danmaku
		cursor, start := "", int64(0)
		for page := 0; page < 200; page++ {
			p, err := list(ctx, seriesID, epID, sdk.DanmakuOptions{Cursor: cursor, StartMs: start})
			if err != nil {
				a.update(func() {
					tr.loading, tr.err = false, err
				})
				return
			}
			if p == nil {
				break
			}
			all = append(all, p.Items...)
			if !p.HasMore {
				break
			}
			switch {
			case p.Cursor != "":
				cursor, start = p.Cursor, 0
			case p.EndMS > start:
				cursor, start = "", p.EndMS
			default:
				page = 200 // no way to go on
			}
		}
		a.update(func() {
			tr.loading, tr.loaded = false, true
			tr.add(all)
			assignLanes(tr.lines, 420)
			// The player draws them at its next frame; ask for one now.
			if p := a.player; p != nil && p.epID == epID {
				a.updatePlayer(p, func() {})
			}
		})
	}()
}

// add takes in the lines the service gave, clean and deduplicated.
func (tr *danmakuTrack) add(items []model.Danmaku) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].OffsetMS < items[j].OffsetMS })
	for _, d := range items {
		if d.ID != "" {
			if tr.ids[d.ID] {
				continue
			}
			tr.ids[d.ID] = true
		}
		text := cleanDanmaku(d.Text)
		if text == "" || tr.repeats(text, d.OffsetMS) {
			continue
		}
		tr.kept[text] = append(tr.kept[text], d.OffsetMS)
		tr.lines = append(tr.lines, bullet{at: max(0, d.OffsetMS), text: text, lane: -1, width: estimateWidth(text)})
	}
	sort.SliceStable(tr.lines, func(i, j int) bool { return tr.lines[i].at < tr.lines[j].at })
}

// repeats reports a text that already shows within a few seconds of at:
// viewers' "+1"s come as copies of the line they agree with.
func (tr *danmakuTrack) repeats(text string, at int64) bool {
	for _, o := range tr.kept[text] {
		if d := at - o; d > -danmakuRepeat && d < danmakuRepeat {
			return true
		}
	}
	return false
}

// assignLanes gives each line a lane where it will not catch the line ahead
// of it. It uses a typical phone width; a wider screen only spreads the
// lines out, and a lane that would collide drops the line instead.
func assignLanes(lines []bullet, screenW float32) {
	const far = int64(1) << 62
	clear := make([]int64, dmLanes)
	exit := make([]int64, dmLanes)
	for i := range clear {
		clear[i], exit[i] = -far, -far
	}
	for i := range lines {
		b := &lines[i]
		speed := (screenW + b.width) / float32(dmFlight) // px per ms
		lane := -1
		for j := 0; j < dmLanes; j++ {
			if b.at >= clear[j] && b.at+int64(screenW/speed) >= exit[j] {
				lane = j
				break
			}
		}
		if lane < 0 {
			b.lane = -1 // too crowded: drop it
			continue
		}
		b.lane = lane
		clear[lane] = b.at + int64((b.width+dmGap)/speed)
		exit[lane] = b.at + dmFlight
	}
}

// estimateWidth is about how wide a line is at dmFont, before a Painter can
// measure it.
func estimateWidth(s string) float32 {
	var w float32
	for _, r := range s {
		if r > 0x2E80 {
			w += dmFont
		} else {
			w += dmFont * 0.56
		}
	}
	return w
}

// drawDanmaku paints the lines due at the playhead over the picture. It is
// called from a Draw callback, which runs again each frame while the video
// plays.
func (a *app) drawDanmaku(p *ui.Painter, r ui.Rect, st *playerState) {
	if !a.danmakuOn || st == nil || st.player == nil {
		return
	}
	tr := a.danmaku[st.epID]
	if tr == nil || len(tr.lines) == 0 {
		return
	}
	pos := st.positionMS()
	if pos <= 0 {
		return
	}
	x0, y0, w, h := videoRect(r, st.videoW, st.videoH)
	if w <= 0 || h <= 0 {
		return
	}
	// Clear of the window's title bar and the controls' top scrim.
	top := y0 + max(float32(64), h*0.08)
	if h*0.3 < 4*dmLineH {
		top = y0 + 40
	}
	shadow := ui.NewTextShadow(0, 1.5, 2.5, ui.RGBA(0, 0, 0, 0.75))
	ink := ui.RGBA(255, 255, 255, 0.92)
	for _, b := range tr.lines {
		if b.at > pos {
			break
		}
		if b.lane < 0 || pos >= b.at+dmFlight {
			continue
		}
		span := ui.Span{Text: b.text, Size: dmFont, Weight: 600, Color: ink, Shadow: shadow}
		tw, _ := p.MeasureText(0, span)
		progress := float32(pos-b.at) / float32(dmFlight)
		x := x0 + w - progress*(w+tw)
		y := top + float32(b.lane)*dmLineH
		p.RichText(x, y, 0, span)
	}
	if st.playing {
		p.AnimationFrameRate(30)
	}
}

// videoRect is where a picture of vw by vh pixels shows in r, whole.
func videoRect(r ui.Rect, vw, vh int) (x0, y0, w, h float32) {
	ar := float32(9) / 16
	if vw > 0 && vh > 0 {
		ar = float32(vw) / float32(vh)
	}
	w, h = r.W, r.W/ar
	if h > r.H {
		h, w = r.H, r.H*ar
	}
	return r.X + (r.W-w)/2, r.Y + (r.H-h)/2, w, h
}

// danmakuLabel is the button's text.
func danmakuLabel(on bool) string {
	if on {
		return "弹幕开"
	}
	return "弹幕关"
}
