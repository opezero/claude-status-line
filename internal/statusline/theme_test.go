package statusline

import "testing"

func TestBar(t *testing.T) {
	plain := theme{noColor: true}
	cases := []struct {
		pct, cells int
		want       string
	}{
		{0, 5, "─────"},
		{1, 5, "▏────"}, // 0% 超なら必ず 1/8 は点灯する
		{20, 5, "█────"},
		{37, 12, "████▍───────"},
		{50, 12, "██████──────"},
		{88, 5, "████▍"},
		{100, 5, "█████"},
		{120, 5, "█████"}, // 100% 超でも溢れない
	}
	for _, c := range cases {
		if got := plain.bar(c.pct, c.cells); got != c.want {
			t.Errorf("bar(%d, %d) = %q, want %q", c.pct, c.cells, got, c.want)
		}
	}
}

func TestGrad(t *testing.T) {
	full := theme{truecolor: true}
	cases := []struct {
		pct  int
		want string
	}{
		{0, "\033[38;2;48;209;88m"}, // systemGreen
		{49, "\033[38;2;250;213;12m"},
		{50, "\033[38;2;255;214;10m"},
		{79, "\033[38;2;255;161;10m"},
		{80, "\033[38;2;255;159;10m"}, // systemOrange
		{100, "\033[38;2;255;69;58m"}, // systemRed
	}
	for _, c := range cases {
		if got := full.grad(c.pct); got != c.want {
			t.Errorf("grad(%d) = %q, want %q", c.pct, got, c.want)
		}
	}

	basic := theme{}
	for _, c := range []struct {
		pct  int
		want string
	}{{0, "\033[32m"}, {50, "\033[33m"}, {80, "\033[31m"}} {
		if got := basic.grad(c.pct); got != c.want {
			t.Errorf("8色 grad(%d) = %q, want %q", c.pct, got, c.want)
		}
	}

	if got := (theme{noColor: true}).grad(50); got != "" {
		t.Errorf("NO_COLOR 時の grad = %q, want 空文字", got)
	}
}

func TestEmphasis(t *testing.T) {
	tm := theme{bold: "\033[1m"}
	if got := tm.emphasis(89, 90); got != "" {
		t.Errorf("閾値未満で強調された: %q", got)
	}
	if got := tm.emphasis(90, 90); got != "\033[1m" {
		t.Errorf("閾値以上で強調されない: %q", got)
	}
}
