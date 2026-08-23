package statusline

import "testing"

func TestFmtNum(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1.0k"},
		{12345, "12.3k"},
		{999999, "999.9k"},
		{1000000, "1.0M"},
		{1234567, "1.2M"},
	}
	for _, c := range cases {
		if got := fmtNum(c.in); got != c.want {
			t.Errorf("fmtNum(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCtxLabel(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{200000, "200k"},
		{1000000, "1M"},
		{123456, "123.4k"},
		{500, "500"},
	}
	for _, c := range cases {
		if got := ctxLabel(c.in); got != c.want {
			t.Errorf("ctxLabel(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatElapsed(t *testing.T) {
	cases := []struct {
		ms   float64
		want string
	}{
		{0, ""},
		{800, ""}, // 1 秒未満は出さない
		{1000, "1s"},
		{59999, "59s"},
		{60000, "1min"},
		{810000, "13min"}, // 13.5 分は切り捨て
		{3600000, "1h"},   // 1.0h は "1h"
		{5040000, "1.4h"},
		{7200000, "2h"},
		{50000000, "13.9h"},
	}
	for _, c := range cases {
		if got := formatElapsed(c.ms); got != c.want {
			t.Errorf("formatElapsed(%v) = %q, want %q", c.ms, got, c.want)
		}
	}
}

func TestSplitElapsed(t *testing.T) {
	cases := []struct{ in, num, unit string }{
		{"1.4h", "1.4", "h"},
		{"13min", "13", "min"},
		{"42s", "42", "s"},
		{"", "", ""},
		{"abc", "", "abc"},
	}
	for _, c := range cases {
		num, unit := splitElapsed(c.in)
		if num != c.num || unit != c.unit {
			t.Errorf("splitElapsed(%q) = (%q, %q), want (%q, %q)", c.in, num, unit, c.num, c.unit)
		}
	}
}

func TestPaceOf(t *testing.T) {
	const now = 1_700_000_000
	cases := []struct {
		name   string
		pct    int
		reset  int64
		window int64
		want   int
	}{
		{"リセット時刻が不明", 50, 0, fiveHourWindow, 0},
		{"ウィンドウ外", 50, now + fiveHourWindow + 100, fiveHourWindow, 0},
		{"経過が浅い", 50, now + 17500, fiveHourWindow, 0},
		{"ちょうど使い切るペース", 70, now + 5400, fiveHourWindow, 100},
		{"枯渇ペース", 88, now + 5400, fiveHourWindow, 125},
		{"余裕がある", 20, now + 9000, fiveHourWindow, 40},
		{"リセット済み", 90, now - 10, fiveHourWindow, 90},
	}
	for _, c := range cases {
		if got := paceOf(c.pct, c.reset, c.window, now); got != c.want {
			t.Errorf("%s: paceOf(%d, ...) = %d, want %d", c.name, c.pct, got, c.want)
		}
	}
}

func TestFmtPace(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{101, "1.0"},
		{125, "1.2"},
		{290, "2.9"},
		{1000, "10.0"},
	}
	for _, c := range cases {
		if got := fmtPace(c.in); got != c.want {
			t.Errorf("fmtPace(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUntil(t *testing.T) {
	const now = 1_700_000_000
	plain := theme{noColor: true}
	cases := []struct {
		reset int64
		want  string
	}{
		{0, "now"},
		{now - 10, "now"},
		{now + 30, "30s"},
		{now + 90, "1min"},
		{now + 5400, "1.5h"},
		{now + 11400, "3.1h"},
		{now + 90000, "1.0d"},
		{now + 440000, "5.0d"},
	}
	for _, c := range cases {
		if got := plain.until(c.reset, now); got != c.want {
			t.Errorf("until(%d) = %q, want %q", c.reset, got, c.want)
		}
	}
}
