package main

import (
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
	"github.com/egoist/mygo/ui"
)

func TestVideoRect(t *testing.T) {
	x, y, w, h := videoRect(uiRect(0, 0, 400, 800), 1080, 1920)
	if x != 0 || w != 400 || h < 710 || h > 712 || y < 44 || y > 45 {
		t.Fatalf("rect %.1f %.1f %.1f %.1f", x, y, w, h)
	}
	x, y, w, h = videoRect(uiRect(0, 0, 800, 400), 1920, 1080)
	if y != 0 || h != 400 || w < 711 || w > 712 || x < 44 || x > 45 {
		t.Fatalf("rect %.1f %.1f %.1f %.1f", x, y, w, h)
	}
}

func uiRect(x, y, w, h float32) ui.Rect { return ui.Rect{X: x, Y: y, W: w, H: h} }

func TestExpired(t *testing.T) {
	if !expired(nil) {
		t.Fatal("nil is not expired")
	}
	now := time.Now()
	if expired(&model.Playback{ExpiresAt: now.Add(5 * time.Minute).Unix()}) {
		t.Fatal("a model good for five minutes is expired")
	}
	if !expired(&model.Playback{ExpiresAt: now.Add(30 * time.Second).Unix()}) {
		t.Fatal("a model that expires in half a minute is not expired")
	}
	if expired(&model.Playback{}) {
		t.Fatal("a model with no expiry is expired")
	}
}

func TestFormatTime(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                           "0:00",
		9 * time.Second:             "0:09",
		75 * time.Second:            "1:15",
		2*time.Hour + 3*time.Minute: "123:00",
	} {
		if got := formatTime(d); got != want {
			t.Errorf("formatTime(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestSwipeStep(t *testing.T) {
	cases := []struct {
		dy, vy float32
		want   int
	}{
		{-80, 0, 1},    // up, far enough
		{-20, -700, 1}, // up, a flick
		{80, 0, -1},    // down
		{20, 700, -1},  // down, a flick
		{-30, 0, 0},    // too short
		{0, 0, 0},      // a tap
	}
	for _, c := range cases {
		if got := swipeStep(c.dy, c.vy); got != c.want {
			t.Errorf("swipeStep(%v, %v) = %d, want %d", c.dy, c.vy, got, c.want)
		}
	}
}

func TestOrientationLabel(t *testing.T) {
	if got := orientationLabel(480, 800); got != "横屏" {
		t.Fatalf("portrait label %q", got)
	}
	if got := orientationLabel(800, 480); got != "竖屏" {
		t.Fatalf("landscape label %q", got)
	}
}

func TestEpisodePreview(t *testing.T) {
	a := testApp(t)
	a.series["s1"] = sampleSeries()
	st := &playerState{seriesID: "s1", number: 3}
	if pv := a.episodePreview(st, 1); pv == nil || pv.seriesID != "s1" || pv.number != 4 || pv.dir != 1 {
		t.Fatalf("next preview %+v", pv)
	}
	if pv := a.episodePreview(st, -1); pv == nil || pv.number != 2 || pv.dir != -1 {
		t.Fatalf("previous preview %+v", pv)
	}
	st.number = len(a.series["s1"].episodes)
	if pv := a.episodePreview(st, 1); pv != nil {
		t.Fatalf("preview past the last episode: %+v", pv)
	}
	if pv := a.episodePreview(st, 0); pv != nil {
		t.Fatalf("preview without a direction: %+v", pv)
	}
}
