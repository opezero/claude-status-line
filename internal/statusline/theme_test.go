package statusline

import (
	"strings"
	"testing"
)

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
		if got := plain.bar(c.pct, c.cells, -1, false); got != c.want {
			t.Errorf("bar(%d, %d) = %q, want %q", c.pct, c.cells, got, c.want)
		}
	}
}

// 目印は塗りの上にも軌道の上にも置ける。
func TestBarMark(t *testing.T) {
	plain := theme{noColor: true}
	for _, c := range []struct {
		pct, mark int
		want      string
	}{{50, 2, "██┃█────"}, {25, 6, "██────┃─"}, {0, 0, "┃───────"}} {
		if got := plain.bar(c.pct, 8, c.mark, false); got != c.want {
			t.Errorf("bar(%d, 8, %d) = %q, want %q", c.pct, c.mark, got, c.want)
		}
	}
}

// 残量計は左端が危険色で、満タンでも減っても同じマスは同じ色になる。
func TestBarDrain(t *testing.T) {
	seed := theme{truecolor: true, seed: true, track: "T"}
	for _, pct := range []int{100, 50} {
		if got := seed.bar(pct, 4, -1, true); !strings.HasPrefix(got, seed.grad(88)+"█"+seed.grad(63)+"█") {
			t.Errorf("bar(%d) の左端 2 マスの色が違う: %q", pct, got)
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

	seed := theme{truecolor: true, seed: true}
	for _, c := range []struct {
		pct  int
		want string
	}{{0, "\033[38;2;12;28;130m"}, {34, "\033[38;2;24;66;225m"}, {50, "\033[38;2;242;242;247m"}, {68, "\033[38;2;255;204;0m"}, {100, "\033[38;2;255;45;45m"}} {
		if got := seed.grad(c.pct); got != c.want {
			t.Errorf("SEED grad(%d) = %q, want %q", c.pct, got, c.want)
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
