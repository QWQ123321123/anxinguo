package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Icons are drawn with paths in a 24 by 24 box, in the color a button asks
// for, so one function serves the bars, buttons and menus of every theme.

func iconStroke(p *ui.Painter, l *ui.Path, c ui.Color) { p.StrokePath(l, 1.8, c) }

func iconDiscover(p *ui.Painter, r ui.Rect, c ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H) * 0.36
	var ring ui.Path
	ring.Circle(cx, cy, rad)
	iconStroke(p, &ring, c)
	var needle ui.Path
	needle.MoveTo(cx, cy-rad*0.62).
		LineTo(cx+rad*0.34, cy).
		LineTo(cx, cy+rad*0.62).
		LineTo(cx-rad*0.34, cy).
		Close()
	p.FillPath(&needle, c)
}

func iconSearch(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.Circle(r.X+r.W*0.43, r.Y+r.H*0.43, r.W*0.26)
	l.MoveTo(r.X+r.W*0.63, r.Y+r.H*0.63).LineTo(r.X+r.W*0.83, r.Y+r.H*0.83)
	iconStroke(p, &l, c)
}

func iconMine(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.Circle(r.X+r.W/2, r.Y+r.H*0.34, r.W*0.16)
	l.MoveTo(r.X+r.W*0.18, r.Y+r.H*0.84).
		QuadTo(r.X+r.W*0.18, r.Y+r.H*0.58, r.X+r.W/2, r.Y+r.H*0.58).
		QuadTo(r.X+r.W*0.82, r.Y+r.H*0.58, r.X+r.W*0.82, r.Y+r.H*0.84)
	iconStroke(p, &l, c)
}

func iconHome(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.15, r.Y+r.H*0.48).
		LineTo(r.X+r.W*0.5, r.Y+r.H*0.18).
		LineTo(r.X+r.W*0.85, r.Y+r.H*0.48)
	l.MoveTo(r.X+r.W*0.24, r.Y+r.H*0.44).
		LineTo(r.X+r.W*0.24, r.Y+r.H*0.84).
		LineTo(r.X+r.W*0.76, r.Y+r.H*0.84).
		LineTo(r.X+r.W*0.76, r.Y+r.H*0.44)
	iconStroke(p, &l, c)
}

func iconList(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	for i := 0; i < 3; i++ {
		y := r.Y + r.H*(0.28+0.22*float32(i))
		l.MoveTo(r.X+r.W*0.2, y).LineTo(r.X+r.W*0.8, y)
	}
	iconStroke(p, &l, c)
}

func iconClock(p *ui.Painter, r ui.Rect, c ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	var l ui.Path
	l.Circle(cx, cy, r.W*0.34)
	l.MoveTo(cx, cy-r.H*0.2).LineTo(cx, cy).LineTo(cx+r.W*0.16, cy+r.H*0.1)
	iconStroke(p, &l, c)
}

func iconStar(p *ui.Painter, r ui.Rect, c ui.Color, filled bool) {
	var l ui.Path
	cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)*0.42
	for i := 0; i < 10; i++ {
		rad := rr
		if i%2 == 1 {
			rad *= 0.46
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		x, y := cx+float32(math.Cos(a))*rad, cy+float32(math.Sin(a))*rad
		if i == 0 {
			l.MoveTo(x, y)
		} else {
			l.LineTo(x, y)
		}
	}
	l.Close()
	if filled {
		p.FillPath(&l, c)
		return
	}
	iconStroke(p, &l, c)
}

func iconStarOff(p *ui.Painter, r ui.Rect, c ui.Color) { iconStar(p, r, c, false) }
func iconStarOn(p *ui.Painter, r ui.Rect, c ui.Color)  { iconStar(p, r, c, true) }

func iconSettings(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	for i := 0; i < 3; i++ {
		y := r.Y + r.H*(0.26+0.24*float32(i))
		l.MoveTo(r.X+r.W*0.16, y).LineTo(r.X+r.W*0.84, y)
	}
	iconStroke(p, &l, c)
	var knobs ui.Path
	knobs.Circle(r.X+r.W*0.36, r.Y+r.H*0.26, r.W*0.075)
	knobs.Circle(r.X+r.W*0.64, r.Y+r.H*0.5, r.W*0.075)
	knobs.Circle(r.X+r.W*0.44, r.Y+r.H*0.74, r.W*0.075)
	p.FillPath(&knobs, c)
}

func iconPlay(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.34, r.Y+r.H*0.2).
		LineTo(r.X+r.W*0.8, r.Y+r.H*0.5).
		LineTo(r.X+r.W*0.34, r.Y+r.H*0.8).
		Close()
	p.FillPath(&l, c)
}

func iconPause(p *ui.Painter, r ui.Rect, c ui.Color) {
	w := r.W * 0.14
	h := r.H * 0.56
	y := r.Y + r.H*0.22
	p.Fill(ui.Rect{X: r.X + r.W*0.32, Y: y, W: w, H: h}, c, 2)
	p.Fill(ui.Rect{X: r.X + r.W*0.54, Y: y, W: w, H: h}, c, 2)
}

func iconBack(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.6, r.Y+r.H*0.22).
		LineTo(r.X+r.W*0.36, r.Y+r.H*0.5).
		LineTo(r.X+r.W*0.6, r.Y+r.H*0.78)
	iconStroke(p, &l, c)
}

func iconMore(p *ui.Painter, r ui.Rect, c ui.Color) {
	for i := 0; i < 3; i++ {
		y := r.Y + r.H*(0.24+0.26*float32(i))
		p.Fill(ui.Rect{X: r.X + r.W*0.43, Y: y, W: r.W * 0.14, H: r.W * 0.14}, c, r.W*0.07)
	}
}

func iconClose(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.28, r.Y+r.H*0.28).LineTo(r.X+r.W*0.72, r.Y+r.H*0.72)
	l.MoveTo(r.X+r.W*0.72, r.Y+r.H*0.28).LineTo(r.X+r.W*0.28, r.Y+r.H*0.72)
	iconStroke(p, &l, c)
}

func iconNext(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.24).
		LineTo(r.X+r.W*0.64, r.Y+r.H*0.5).
		LineTo(r.X+r.W*0.3, r.Y+r.H*0.76).
		Close()
	p.FillPath(&l, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.7, Y: r.Y + r.H*0.24, W: r.W * 0.07, H: r.H * 0.52}, c, 1)
}

func iconPrev(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.7, r.Y+r.H*0.24).
		LineTo(r.X+r.W*0.36, r.Y+r.H*0.5).
		LineTo(r.X+r.W*0.7, r.Y+r.H*0.76).
		Close()
	p.FillPath(&l, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.23, Y: r.Y + r.H*0.24, W: r.W * 0.07, H: r.H * 0.52}, c, 1)
}

func iconCheck(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.2, r.Y+r.H*0.52).
		LineTo(r.X+r.W*0.42, r.Y+r.H*0.74).
		LineTo(r.X+r.W*0.8, r.Y+r.H*0.28)
	iconStroke(p, &l, c)
}

func iconLock(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.34, r.Y+r.H*0.46).
		LineTo(r.X+r.W*0.34, r.Y+r.H*0.34).
		QuadTo(r.X+r.W*0.34, r.Y+r.H*0.18, r.X+r.W*0.5, r.Y+r.H*0.18).
		QuadTo(r.X+r.W*0.66, r.Y+r.H*0.18, r.X+r.W*0.66, r.Y+r.H*0.34).
		LineTo(r.X+r.W*0.66, r.Y+r.H*0.46)
	iconStroke(p, &l, c)
	p.Fill(ui.Rect{X: r.X + r.W*0.28, Y: r.Y + r.H*0.44, W: r.W * 0.44, H: r.H * 0.36}, c, 3)
}

func iconFlame(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.5, r.Y+r.H*0.12).
		QuadTo(r.X+r.W*0.78, r.Y+r.H*0.36, r.X+r.W*0.7, r.Y+r.H*0.58).
		QuadTo(r.X+r.W*0.66, r.Y+r.H*0.7, r.X+r.W*0.5, r.Y+r.H*0.7).
		QuadTo(r.X+r.W*0.34, r.Y+r.H*0.7, r.X+r.W*0.3, r.Y+r.H*0.58).
		QuadTo(r.X+r.W*0.22, r.Y+r.H*0.36, r.X+r.W*0.5, r.Y+r.H*0.12).
		Close()
	p.FillPath(&l, c)
}

// tabIcons are the bottom bar's.
var tabIcons = []func(*ui.Painter, ui.Rect, ui.Color){
	iconDiscover,
	iconSearch,
	iconMine,
}

// iconLeaf is 安心果's mark: one leaf, one quiet line.
func iconLeaf(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.16, r.Y+r.H*0.82).
		QuadTo(r.X+r.W*0.42, r.Y+r.H*0.78, r.X+r.W*0.56, r.Y+r.H*0.56).
		QuadTo(r.X+r.W*0.72, r.Y+r.H*0.30, r.X+r.W*0.86, r.Y+r.H*0.16).
		QuadTo(r.X+r.W*0.78, r.Y+r.H*0.68, r.X+r.W*0.47, r.Y+r.H*0.82).
		QuadTo(r.X+r.W*0.30, r.Y+r.H*0.90, r.X+r.W*0.16, r.Y+r.H*0.82)
	l.MoveTo(r.X+r.W*0.25, r.Y+r.H*0.78).
		QuadTo(r.X+r.W*0.48, r.Y+r.H*0.62, r.X+r.W*0.72, r.Y+r.H*0.38)
	iconStroke(p, &l, c)
}

// iconTheater is a curtain and a stage, for 剧场.
func iconTheater(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.14, r.Y+r.H*0.22).
		LineTo(r.X+r.W*0.86, r.Y+r.H*0.22).
		LineTo(r.X+r.W*0.86, r.Y+r.H*0.82).
		LineTo(r.X+r.W*0.14, r.Y+r.H*0.82).Close()
	l.MoveTo(r.X+r.W*0.14, r.Y+r.H*0.22).
		QuadTo(r.X+r.W*0.34, r.Y+r.H*0.42, r.X+r.W*0.50, r.Y+r.H*0.22).
		QuadTo(r.X+r.W*0.66, r.Y+r.H*0.42, r.X+r.W*0.86, r.Y+r.H*0.22)
	l.MoveTo(r.X+r.W*0.14, r.Y+r.H*0.82).
		QuadTo(r.X+r.W*0.34, r.Y+r.H*0.62, r.X+r.W*0.50, r.Y+r.H*0.82).
		QuadTo(r.X+r.W*0.66, r.Y+r.H*0.62, r.X+r.W*0.86, r.Y+r.H*0.82)
	iconStroke(p, &l, c)
}

func iconChevron(p *ui.Painter, r ui.Rect, c ui.Color) {
	var l ui.Path
	l.MoveTo(r.X+r.W*0.38, r.Y+r.H*0.22).
		LineTo(r.X+r.W*0.66, r.Y+r.H*0.50).
		LineTo(r.X+r.W*0.38, r.Y+r.H*0.78)
	iconStroke(p, &l, c)
}

func iconSpark(p *ui.Painter, r ui.Rect, c ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	var l ui.Path
	l.MoveTo(cx, r.Y+r.H*0.12).
		LineTo(cx+r.W*0.13, cy-r.H*0.13).
		LineTo(r.X+r.W*0.88, cy).
		LineTo(cx+r.W*0.13, cy+r.H*0.13).
		LineTo(cx, r.Y+r.H*0.88).
		LineTo(cx-r.W*0.13, cy+r.H*0.13).
		LineTo(r.X+r.W*0.12, cy).
		LineTo(cx-r.W*0.13, cy-r.H*0.13).Close()
	p.FillPath(&l, c)
}
