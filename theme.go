package main

import "github.com/egoist/mygo/ui"

// The 灯下剧场 palette: warm paper and ink in the light, deep night in the
// dark, with cinnabar for what acts and jade for what is kept.
var (
	brand = ui.Hex("#2F5D4A") // 安心果's mark

	cPaper     = ui.Hex("#F5EFE4")
	cPaperDeep = ui.Hex("#EDE4D4")
	cSurface   = ui.Hex("#FFFCF6")
	cInk       = ui.Hex("#171B18")
	cInkSoft   = ui.Hex("#3D423C")
	cMuted     = ui.Hex("#6F675C")
	cLine      = ui.RGBA(23, 27, 24, 0.11)

	cAccent      = ui.Hex("#B23F29")
	cAccentDeep  = ui.Hex("#98341F")
	cAccentSoft  = ui.Hex("#F3D9CE")
	cJade        = ui.Hex("#2F5D4A")
	cJadeSoft    = ui.Hex("#DDE9E0")
	cWarm        = ui.Hex("#F6E3D0")
	cMint        = ui.Hex("#DDE9E0")
	cNight       = ui.Hex("#0B0D0C")
	cNightRaised = ui.Hex("#151A16")
	cCream       = ui.Hex("#F7F1E6")
	cNightLine   = ui.RGBA(247, 241, 230, 0.12)
	cNightMuted  = ui.RGBA(247, 241, 230, 0.62)
)

// appTheme is the app's light or dark theme, carrying the same accent,
// type hierarchy and quiet surfaces as the design.
func appTheme(dark bool) *ui.Theme {
	var t ui.Theme
	if dark {
		t = *ui.DarkTheme()
		t.Background = cNight
		t.Surface = cNightRaised
		t.SurfaceHover = ui.Hex("#1C231E")
		t.SurfacePressed = ui.Hex("#242D27")
		t.Border = cNightLine
		t.Text = cCream
		t.TextMuted = cNightMuted
		t.Accent = ui.Hex("#D46345")
		t.AccentHover = ui.Hex("#E07858")
		t.AccentPressed = ui.Hex("#BD5237")
		t.AccentText = ui.Hex("#FFF8F0")
		t.InactiveAccent = t.Accent
		t.Focus = t.Accent
		t.Danger = ui.Hex("#E06A5A")
		t.Warning = ui.Hex("#D9A35E")
		t.Success = cJadeSoft
	} else {
		t = *ui.LightTheme()
		t.Background = cPaper
		t.Surface = cSurface
		t.SurfaceHover = cPaperDeep
		t.SurfacePressed = ui.Hex("#E3D8C6")
		t.Border = cLine
		t.Text = cInk
		t.TextMuted = cMuted
		t.Accent = cAccent
		t.AccentHover = cAccentDeep
		t.AccentPressed = ui.Hex("#842C19")
		t.AccentText = ui.Hex("#FFF9F3")
		t.InactiveAccent = t.Accent
		t.Focus = t.Accent
		t.Danger = cAccentDeep
		t.Warning = ui.Hex("#A86B24")
		t.Success = cJade
	}
	return &t
}

// darkStageTheme is for pages that are always dark, like 剧场, a series
// and the player, even under a light system.
func darkStageTheme() *ui.Theme {
	return appTheme(true)
}
