package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var playerWhite = ui.RGB(255, 255, 255)

// playerPage is the /play/{id} page. It starts the series where the viewer
// was when the page is reached without a player, as a restored route or a
// forward does.
func (a *app) playerPage(c *ui.Context, id string) {
	if a.router.Path() != "/play/"+id {
		return // the page the router is leaving
	}
	st := a.player
	if st == nil || st.seriesID != id {
		sp := a.seriesPage(id)
		if sp.series != nil && len(sp.episodes) > 0 {
			sid, n, start, _ := a.resumePoint(sp)
			a.play(sid, n, start)
		} else {
			a.play(id, 1, 0)
		}
		return
	}
	a.playerView(c)
}

func (a *app) playerView(c *ui.Context) {
	st := a.player
	if st == nil {
		return
	}
	dark := *ui.DarkTheme()
	dark.Accent = brand
	black := ui.RGB(0, 0, 0)
	// The controls stay: on some Android builds the video's native view
	// takes the touches once it is on screen, and a hidden bar could not be
	// brought back.
	st.controls, st.controlsAt = true, time.Now()
	ui.Themed(c, &dark).Fill().Background(black).Children(func() {
		switch st.state {
		case playReady:
			a.playerSurface(c, st)
		case playFailed:
			a.playerFailed(c, st)
		default:
			a.playerPreparing(c, st)
		}
		// The root is padded by what the system covers: the status bar, the
		// cutout, the navigation bar. On some builds the surface behind that
		// padding shows its own white; paint those strips black, so the
		// picture sits in a black frame in both orientations.
		a.playerSafeEdges(c)
	})
}

// playerSafeEdges covers the window's inset strips with black, above the
// padded content, so a cutout or system bar never shows a white border.
func (a *app) playerSafeEdges(c *ui.Context) {
	top, right, bottom, left := c.SafeArea()
	if top <= 0 && right <= 0 && bottom <= 0 && left <= 0 {
		return
	}
	black := ui.RGB(0, 0, 0)
	ui.Overlay(c, func() {
		if top > 0 {
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(top).Background(black)
		}
		if bottom > 0 {
			ui.Box(c).Absolute().Bottom(0).Left(0).Right(0).Height(bottom).Background(black)
		}
		if left > 0 {
			ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(left).Background(black)
		}
		if right > 0 {
			ui.Box(c).Absolute().Right(0).Top(0).Bottom(0).Width(right).Background(black)
		}
	})
}

// playerSurface is the picture, its 弹幕, and the controls over it. The
// page slides with a swipe; the preview under it is the episode a release
// goes to, as 红果's vertical player turns from one episode to the next.
func (a *app) playerSurface(c *ui.Context, st *playerState) {
	if st.player == nil {
		return
	}
	_, h := c.Size()
	offset := a.playerSlide(c, st)

	pv := st.preview
	switch {
	case st.swipe.Y < -2:
		pv = a.episodePreview(st, 1)
	case st.swipe.Y > 2:
		pv = a.episodePreview(st, -1)
	}
	if pv != nil {
		a.playerPreviewPage(c, pv, offset, h)
	}

	// The video itself takes no touch: the controls and the swipe layer
	// over it do.
	page := ui.Box(c).Key("player-moving").Absolute().Fill().
		Background(ui.RGB(0, 0, 0)).Translate(0, offset)
	page.Children(func() {
		ui.WebView(c, st.player).Fill().IgnoreInput(true)
		// Scrims keep the white controls legible over a bright picture. They
		// go under the 弹幕, which fly over the picture's upper part.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(150).PassThrough().
			LinearGradient(ui.LinearGradient{
				From: ui.RGBA(0, 0, 0, 0.62), To: ui.RGBA(0, 0, 0, 0), Angle: 180,
			})
		ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(240).PassThrough().
			LinearGradient(ui.LinearGradient{
				From: ui.RGBA(0, 0, 0, 0), To: ui.RGBA(0, 0, 0, 0.72), Angle: 180,
			})
		ui.Box(c).Absolute().Fill().PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
			a.drawDanmaku(p, r, st)
		})
		if !st.sliding {
			a.playerGesture(c, st)
		}
		if !st.sliding {
			// The controls fade as the page leaves, rather than vanishing
			// at the first pixel of the drag.
			fade := offset
			if fade < 0 {
				fade = -fade
			}
			if alpha := 1 - min(1, fade/110); alpha > 0.01 {
				ui.Box(c).Absolute().Fill().Opacity(alpha).PassThrough().Children(func() {
					a.playerControls(c, st)
				})
			}
		}
	})

	// The hint stays still while the page moves under the finger.
	if !st.sliding {
		switch {
		case st.swipe.Y < -48 && pv == nil:
			a.gestureHint(c, "已经是最后一集")
		case st.swipe.Y < -48:
			a.gestureHint(c, "松开看下一集")
		case st.swipe.Y > 48 && pv == nil:
			a.gestureHint(c, "已经是第一集")
		case st.swipe.Y > 48:
			a.gestureHint(c, "松开看上一集")
		}
	}
}

// playerSlide is how far the page is from its place, in DIPs, and runs the
// page transition: the finger while dragging, a spring to the target after.
func (a *app) playerSlide(c *ui.Context, st *playerState) float32 {
	_, h := c.Size()
	target := min(h, max(-h, st.swipe.Y))
	anim := ui.Animation{Duration: time.Millisecond, Ease: ui.Linear}
	if st.sliding {
		target = min(h, max(-h, st.slideTo))
		anim = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut}
	}
	offset := ui.Box(c).Key("player-slide-value").AnimateTo("offset", target, anim)
	return min(h, max(-h, offset))
}

// episodePreview is the page a swipe toward dir would turn to, or nil at
// the end of the series.
func (a *app) episodePreview(st *playerState, dir int) *episodePreview {
	if dir == 0 {
		return nil
	}
	sp := a.series[st.seriesID]
	if sp == nil || sp.series == nil {
		return nil
	}
	ep, ok := sp.episode(st.number + dir)
	if !ok || !ep.Playable {
		return nil
	}
	cover := ep.CoverURL
	if cover == "" {
		cover = sp.series.CoverURL
	}
	title := ep.Title
	if title == "" {
		title = sp.series.Title
	}
	return &episodePreview{
		seriesID: sp.id, number: ep.Number, title: title, cover: cover, dir: dir,
	}
}

// playerPreviewPage is the next or previous episode's page, under the
// current one during the swipe; y is where its top is.
func (a *app) playerPreviewPage(c *ui.Context, pv *episodePreview, offset, h float32) {
	if pv == nil || h <= 0 {
		return
	}
	y := h
	if pv.dir < 0 {
		y = -h
	}
	a.playerPreviewAt(c, pv, y+offset, h)
}

// playerPreviewAt draws an episode's page with its top at y.
func (a *app) playerPreviewAt(c *ui.Context, pv *episodePreview, y, h float32) {
	if pv == nil || h <= 0 {
		return
	}
	_, _, bottom, _ := c.SafeArea()
	ui.Box(c).Absolute().Left(0).Right(0).Top(y).Height(h).Clip().
		Background(ui.RGB(0, 0, 0)).Children(func() {
		a.poster(c, pv.cover, 0).Fill()
		ui.Box(c).Absolute().Fill().LinearGradient(ui.LinearGradient{
			From: ui.RGBA(0, 0, 0, 0.08), To: ui.RGBA(0, 0, 0, 0.9), Angle: 180,
		})
		ui.Column(c).Absolute().Left(0).Right(0).Bottom(0).
			Padding(0, 28, bottom+48, 28).Gap(6).Children(func() {
			label := "下一集"
			if pv.dir < 0 {
				label = "上一集"
			}
			ui.Text(c, label).FontSize(12).FontWeight(600).
				TextColor(ui.RGBA(255, 255, 255, 0.64)).LetterSpacing(1.4)
			ui.Textf(c, "第 %d 集", pv.number).FontSize(30).FontWeight(700).
				TextColor(playerWhite)
			if pv.title != "" {
				ui.Text(c, pv.title).FontSize(15).TextColor(ui.RGBA(255, 255, 255, 0.82)).
					MaxLines(2)
			}
		})
	})
}

// playerPreparing is the wait while the episode's stream is looked up.
func (a *app) playerPreparing(c *ui.Context, st *playerState) {
	if st.pendingCard != nil {
		// The swipe showed this episode's page; keep it while the stream
		// connects, so the turn does not end in a black frame.
		_, h := c.Size()
		a.playerPreviewAt(c, st.pendingCard, 0, h)
		top, _, bottom, _ := c.SafeArea()
		ui.Column(c).Fill().Padding(top+16, 24, bottom+16, 24).Center().Gap(12).Children(func() {
			ui.Spinner(c).FontSize(24).TextColor(playerWhite).Label("正在准备")
			ui.Textf(c, "正在加载第 %d 集", st.pendingCard.number).
				FontSize(14).FontWeight(600).TextColor(playerWhite)
			if ui.Button(c.Key("player-cancel"), "返回").Clicked() {
				a.leavePlayer()
			}
		})
		return
	}
	top, _, bottom, _ := c.SafeArea()
	ui.Column(c).Fill().Padding(top+16, 24, bottom+16, 24).Center().Gap(12).Children(func() {
		ui.Spinner(c).FontSize(24).TextColor(playerWhite).Label("正在准备")
		ui.Text(c, a.playerTitle(st)).FontSize(16).FontWeight(600).TextColor(playerWhite).SingleLine()
		msg := st.msg
		if st.pending {
			msg = "正在读取剧集"
		}
		if msg != "" {
			ui.Text(c, msg).FontSize(12).TextColor(ui.RGBA(255, 255, 255, 0.6))
		}
		if ui.Button(c.Key("player-cancel"), "返回").Clicked() {
			a.leavePlayer()
		}
	})
}

// playerFailed says what went wrong and offers to try again.
func (a *app) playerFailed(c *ui.Context, st *playerState) {
	top, _, bottom, _ := c.SafeArea()
	ui.Column(c).Fill().Padding(top+16, 28, bottom+16, 28).Center().Gap(12).Children(func() {
		ui.Text(c, "播放失败").FontSize(17).FontWeight(600).TextColor(playerWhite)
		ui.Text(c, st.msg).FontSize(13).TextColor(ui.RGBA(255, 255, 255, 0.66)).
			TextAlign(ui.Center).MaxWidth(320)
		ui.Row(c).Gap(10).Children(func() {
			if ui.Button(c.Key("player-retry"), "重试").Clicked() {
				a.play(st.seriesID, st.number, st.start)
			}
			if ui.Button(c.Key("player-back"), "返回").Clicked() {
				a.leavePlayer()
			}
		})
	})
}

// playerControls is the top bar and the bottom bar of the player.
func (a *app) playerControls(c *ui.Context, st *playerState) {
	top, right, bottom, left := c.SafeArea()
	white := ui.RGBA(255, 255, 255, 0.94)
	muted := ui.RGBA(255, 255, 255, 0.62)

	ui.Row(c).Absolute().Top(top + 8).Left(left + 12).Right(right + 12).AlignItems(ui.Center).Gap(8).Children(func() {
		if a.playerButton(c, "player-back", 38, "返回", iconBack).Clicked() {
			a.leavePlayer()
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, a.playerTitle(st)).FontSize(15).FontWeight(600).TextColor(white).SingleLine()
			ui.Textf(c, "第 %d 集", st.number).FontSize(11).TextColor(muted).SingleLine()
		})
		if a.playerTextButton(c, "player-rotate", orientationLabel(c.Size()), false).Clicked() {
			a.toggleOrientation(c)
		}
		if a.playerTextButton(c, "player-dm", danmakuLabel(a.danmakuOn), a.danmakuOn).Clicked() {
			a.setDanmaku(!a.danmakuOn)
		}
	})

	// The big play button in the middle.
	ui.Box(c).Absolute().Fill().PassThrough().Center().Children(func() {
		label := "播放"
		draw := iconPlay
		if st.playing {
			label, draw = "暂停", iconPause
		}
		if a.playerButton(c, "player-center", 62, label, draw).Clicked() {
			a.togglePlay(st)
		}
	})

	ui.Column(c).Absolute().Left(left).Right(right).Bottom(0).
		Padding(0, 16, bottom+12, 16).Gap(4).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, formatTime(st.position())).FontSize(11).TextColor(muted).
				Width(44).TextAlign(ui.End).FontFeatures("tnum")
			frac := 0.0
			if st.dur > 0 {
				frac = float64(st.position()) / float64(st.dur)
				frac = min(1, max(0, frac))
			}
			if time.Since(st.seekAt) > 900*time.Millisecond {
				st.slider = frac
			}
			seek := ui.Slider(c.Key("player-seek"), &st.slider, 0, 1).Grow(1)
			if seek.Changed() {
				st.seekAt = time.Now()
				if st.player != nil && st.dur > 0 {
					st.player.Seek(time.Duration(st.slider * float64(st.dur)))
				}
			}
			ui.Text(c, formatTime(st.dur)).FontSize(11).TextColor(muted).
				Width(44).FontFeatures("tnum")
		})
		ui.Row(c).AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
			if a.playerButton(c, "player-prev", 40, "上一集", iconPrev).Clicked() {
				a.step(-1)
			}
			if a.playerTextButton(c, "player-rew", "−10s", false).Clicked() {
				a.seekBy(st, -10*time.Second)
			}
			label, draw := "播放", iconPlay
			if st.playing {
				label, draw = "暂停", iconPause
			}
			if a.playerButton(c, "player-play", 46, label, draw).Clicked() {
				a.togglePlay(st)
			}
			if a.playerTextButton(c, "player-fwd", "+10s", false).Clicked() {
				a.seekBy(st, 10*time.Second)
			}
			if a.playerButton(c, "player-next", 40, "下一集", iconNext).Clicked() {
				a.step(1)
			}
			if a.playerTextButton(c, "player-rate", rateLabel(st.rate), false).Clicked() {
				a.cycleRate(st)
			}
		})
	})
}

// playerGesture is the layer over the video: a finger dragged up turns to
// the next episode, down to the previous, as short-video apps do. The page
// follows the finger and, past the threshold, slides out over the incoming
// episode's page.
func (a *app) playerGesture(c *ui.Context, st *playerState) {
	_, h := c.Size()
	box := ui.Box(c.Key("player-swipe")).Absolute().Fill().
		Draggable(&st.swipe, ui.DraggableOptions{
			Axis:   ui.Vertical,
			Bounds: &ui.Rect{Y: -h, H: 2 * h},
		})
	_, vy, ended := box.DragEnded()
	if !ended {
		return
	}
	dy := st.swipe.Y
	d := swipeStep(dy, vy)
	dir := d
	if dir == 0 {
		// Keep the page under the finger while it springs back.
		switch {
		case dy < 0:
			dir = 1
		case dy > 0:
			dir = -1
		}
	}
	pv := a.episodePreview(st, dir)
	st.swipe = ui.Point{}
	st.slideGen++
	gen := st.slideGen

	if d != 0 && pv != nil {
		// Slide the current page out over the episode it turns to, then
		// start that episode with its page still in place.
		st.sliding = true
		st.slideTo = -float32(d) * h
		st.preview = pv
		time.AfterFunc(260*time.Millisecond, func() {
			a.update(func() {
				if a.player != st || st.slideGen != gen {
					return
				}
				st.sliding, st.slideTo, st.preview = false, 0, nil
				st.pendingCard = pv
				a.step(d)
			})
		})
	} else {
		// Not far enough, or nothing to turn to: the page goes back.
		st.sliding = true
		st.slideTo = 0
		st.preview = pv
		time.AfterFunc(260*time.Millisecond, func() {
			a.update(func() {
				if a.player != st || st.slideGen != gen {
					return
				}
				st.sliding, st.preview = false, nil
			})
		})
	}
	c.Invalidate()
}

// gestureHint is a small pill above the picture while a swipe is under way.
func (a *app) gestureHint(c *ui.Context, s string) {
	top, _, _, _ := c.SafeArea()
	ui.Row(c).Absolute().Top(top + 70).Left(0).Right(0).Justify(ui.Center).PassThrough().
		Children(func() {
			ui.Text(c, s).FontSize(13).FontWeight(600).TextColor(playerWhite).
				Padding(7, 14).Radius(999).Background(ui.RGBA(0, 0, 0, 0.55))
		})
}

// orientationLabel is what the rotate button does: go upright in
// landscape, on the side in portrait.
func orientationLabel(w, h float32) string {
	if w > h {
		return "竖屏"
	}
	return "横屏"
}

// swipeStep is the episode change a swipe asks for: up is the next,
// down the previous. A quick flick counts even when short.
func swipeStep(dy, vy float32) int {
	switch {
	case dy < -56 || vy < -500:
		return 1
	case dy > 56 || vy > 500:
		return -1
	}
	return 0
}

// toggleOrientation turns the screen on its side, or back upright.
func (a *app) toggleOrientation(c *ui.Context) {
	w, h := c.Size()
	if w > h {
		mygo.SetOrientations(mygo.OrientationPortrait)
	} else {
		mygo.SetOrientations(mygo.OrientationLandscape)
	}
	mygo.SystemBars.SetHidden(true)
}

func (a *app) togglePlay(st *playerState) {
	if st.player == nil {
		return
	}
	if st.playing {
		st.player.Pause()
	} else {
		st.player.Play()
	}
	st.controls, st.controlsAt = true, time.Now()
}

func (a *app) seekBy(st *playerState, d time.Duration) {
	if st.player == nil {
		return
	}
	at := st.position() + d
	if at < 0 {
		at = 0
	}
	if st.dur > 0 && at > st.dur {
		at = st.dur
	}
	st.player.Seek(at)
	st.controlsAt = time.Now()
}

var playbackRates = []float64{0.5, 0.75, 1, 1.25, 1.5, 2}

func (a *app) cycleRate(st *playerState) {
	i := 0
	for k, r := range playbackRates {
		if r == st.rate {
			i = k
		}
	}
	st.rate = playbackRates[(i+1)%len(playbackRates)]
	if st.player != nil {
		st.player.SetRate(st.rate)
	}
	st.controlsAt = time.Now()
}

func rateLabel(r float64) string {
	if r == 1 {
		return "1.0×"
	}
	return strconv.FormatFloat(r, 'f', -1, 64) + "×"
}

func formatTime(d time.Duration) string {
	if d < 0 || d > 100*time.Hour {
		d = 0
	}
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// playerTitle is the series' name, as the player's top bar shows it.
func (a *app) playerTitle(st *playerState) string {
	if sp := a.series[st.seriesID]; sp != nil && sp.series != nil {
		return sp.series.Title
	}
	return "安心果"
}

// playerButton is a round, translucent control of the player.
func (a *app) playerButton(c *ui.Context, key string, size float32, label string, draw func(*ui.Painter, ui.Rect, ui.Color)) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(size, size).Radius(size / 2).Center().
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b.Background(ui.RGBA(255, 255, 255, 0.26))
	case b.Hovered():
		b.Background(ui.RGBA(255, 255, 255, 0.16))
	default:
		b.Background(ui.RGBA(0, 0, 0, 0.28))
	}
	b.Children(func() {
		ui.Box(c).Size(size*0.46, size*0.46).Draw(func(p *ui.Painter, r ui.Rect) {
			draw(p, r, playerWhite)
		})
	})
	return b
}

// playerTextButton is a small capsule of text, for 弹幕 and the speed.
func (a *app) playerTextButton(c *ui.Context, key, label string, on bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(32).Padding(0, 10).Radius(10).Center().
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	ink := ui.RGBA(255, 255, 255, 0.9)
	switch {
	case b.Pressed():
		b.Background(ui.RGBA(255, 255, 255, 0.26))
	case b.Hovered():
		b.Background(ui.RGBA(255, 255, 255, 0.16))
	case on:
		b.Background(ui.RGBA(255, 255, 255, 0.18))
	default:
		b.Background(ui.RGBA(0, 0, 0, 0.28))
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(ink).SingleLine()
	})
	return b
}
