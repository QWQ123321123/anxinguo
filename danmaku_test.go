package main

import (
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func TestCleanDanmaku(t *testing.T) {
	cases := map[string]string{
		" [笑哭]\n你好 ": "😂 你好",
		"abc\r\ndef": "abc def",
		"a\u202eb":   "ab", // a direction override is invisible
		"[不懂]你好":     "[不懂]你好",
	}
	for in, want := range cases {
		if got := cleanDanmaku(in); got != want {
			t.Errorf("cleanDanmaku(%q) = %q, want %q", in, got, want)
		}
	}
	long := ""
	for range 60 {
		long += "字"
	}
	if got := cleanDanmaku(long); len([]rune(got)) != danmakuMaxRunes {
		t.Errorf("long line has %d runes, want %d", len([]rune(got)), danmakuMaxRunes)
	}
}

func TestDanmakuRepeats(t *testing.T) {
	tr := newDanmakuTrack("s", "e")
	tr.add([]model.Danmaku{
		{ID: "1", Text: "好笑", OffsetMS: 1000},
		{ID: "2", Text: "好笑", OffsetMS: 2000},
		{ID: "3", Text: "好笑", OffsetMS: 30000},
		{ID: "4", Text: "别的", OffsetMS: 1500},
	})
	if len(tr.lines) != 3 {
		t.Fatalf("lines %+v", tr.lines)
	}
	if tr.lines[0].text != "好笑" || tr.lines[1].text != "别的" || tr.lines[2].at != 30000 {
		t.Fatalf("lines %+v", tr.lines)
	}
}

func TestAssignLanes(t *testing.T) {
	lines := []bullet{
		{at: 0, text: "一", width: 100},
		{at: 10, text: "二", width: 100},
		{at: 20, text: "三", width: 100},
	}
	assignLanes(lines, 400)
	if lines[0].lane != 0 || lines[1].lane != 1 || lines[2].lane != 2 {
		t.Fatalf("lanes %d %d %d", lines[0].lane, lines[1].lane, lines[2].lane)
	}
	// With every lane busy, a line is dropped rather than piling up.
	many := make([]bullet, 20)
	for i := range many {
		many[i] = bullet{at: 0, text: "满", width: 200}
	}
	assignLanes(many, 400)
	dropped := 0
	for _, b := range many {
		if b.lane < 0 {
			dropped++
		}
	}
	if dropped == 0 {
		t.Fatal("no line dropped in a full picture")
	}
}

func TestEstimateWidth(t *testing.T) {
	if estimateWidth("汉字") != 2*dmFont {
		t.Fatalf("CJK width %v", estimateWidth("汉字"))
	}
	if estimateWidth("abc") >= estimateWidth("汉字") {
		t.Fatal("latin text as wide as CJK")
	}
}
