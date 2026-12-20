package statusline

import (
	"fmt"
	"os"
	"strings"
)

// theme は配色。色は「危険度」だけを表し、階層は明度（bold › 通常 › dim）で表現する。
type theme struct {
	reset, bold string
	l1          string // label     (systemGray6)
	l2          string // secondary (systemGray)
	l3          string // tertiary  (systemGray2)
	track       string // バーの軌道 (systemGray5)
	ok          string // systemGreen
	warn        string // systemOrange
	bad         string // systemRed
	blue        string // SEED: 数字用の青（濃い青は細い文字だと沈む）
	gold        string // SEED: 経過位置の目印
	gray        string // SEED: フェイズシフトダウン
	truecolor   bool
	noColor     bool
	seed        bool // THEME=seed
	down        bool // SEED でキャッシュが失効している（バーの色を落とす）
}

func newTheme() theme {
	seed := os.Getenv("THEME") == "seed"
	if os.Getenv("NO_COLOR") != "" {
		return theme{noColor: true, seed: seed}
	}
	t := theme{reset: "\033[0m", bold: "\033[1m", seed: seed}
	switch os.Getenv("COLORTERM") {
	case "truecolor", "24bit":
		t.truecolor = true
	}
	if t.truecolor {
		t.l1 = "\033[38;2;242;242;247m"
		t.l2 = "\033[38;2;174;174;178m"
		t.l3 = "\033[38;2;99;99;102m"
		t.track = "\033[38;2;58;58;60m"
		t.ok = "\033[38;2;48;209;88m"
		t.warn = "\033[38;2;255;159;10m"
		t.bad = "\033[38;2;255;69;58m"
		t.blue = "\033[38;2;92;140;255m"
		t.gold = "\033[38;2;255;214;10m"
		t.gray = "\033[38;2;142;142;147m"
	} else {
		t.l1 = "\033[97m"
		t.l2 = "\033[37m"
		t.l3 = "\033[90m"
		t.track = "\033[90m"
		t.ok = "\033[32m"
		t.warn = "\033[33m"
		t.bad = "\033[31m"
		t.blue = "\033[94m"
		t.gold = "\033[33m"
		t.gray = "\033[37m"
	}
	return t
}

// stop はグラデーションの通過点。
type stop struct{ at, r, g, b int }

var (
	// systemGreen → Yellow → Orange → Red
	standardStops = []stop{{0, 48, 209, 88}, {50, 255, 214, 10}, {80, 255, 159, 10}, {100, 255, 69, 58}}
	// 濃紺 → 青 → 白 → 金 → 赤（ストライクフリーダムの配色）
	seedStops = []stop{{0, 12, 28, 130}, {34, 24, 66, 225}, {50, 242, 242, 247}, {68, 255, 204, 0}, {100, 255, 45, 45}}
)

// grad は使用率を色に写す。色は危険度だけを意味する。
func (t theme) grad(p int) string {
	if t.noColor {
		return ""
	}
	p = min(p, 100)
	if !t.truecolor {
		switch {
		case t.seed && p < 40:
			return "\033[34m"
		case t.seed && p < 60:
			return "\033[97m"
		case !t.seed && p < 50:
			return "\033[32m"
		case p < 80:
			return "\033[33m"
		default:
			return "\033[31m"
		}
	}
	stops := standardStops
	if t.seed {
		stops = seedStops
	}
	i := 1
	for i < len(stops)-1 && p >= stops[i].at {
		i++
	}
	a, b := stops[i-1], stops[i]
	mix := func(from, to int) int { return from + (to-from)*(p-a.at)/(b.at-a.at) }
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", mix(a.r, b.r), mix(a.g, b.g), mix(a.b, b.b))
}

// numColor は使用率の数字の色。
func (t theme) numColor(p int) string {
	switch {
	case t.down:
		return t.l2
	case t.seed && p < 40:
		return t.blue
	default:
		return t.grad(p)
	}
}

// markColor は経過位置の目印の色。
func (t theme) markColor() string {
	switch {
	case t.down:
		return t.l2
	case t.seed:
		return t.gold
	default:
		return t.l1
	}
}

// emphasis は閾値を超えたときだけ太字を返す。平常時は静かにしておく。
func (t theme) emphasis(pct, warn int) string {
	if pct >= warn {
		return t.bold
	}
	return ""
}

// unit は値と単位を分けて描く（単位は一段落とす）。
func (t theme) unit(value, color, suffix string) string {
	return color + value + t.l3 + suffix + t.reset
}

const (
	blockFull  = "█"
	blockTrack = "─"
	blockMark  = "┃"
)

// 1 マスを 1/8 刻みで埋めるための部分ブロック。
var blockParts = [7]string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// bar は 1 マス = 1/8 精度のバーを描く。
//
// マスごとに、そこまで使ったときの危険度の色で塗る。
// mark は枠の経過位置の目印を置くマス（-1 なら置かない）。
// drain なら残量計として描く（左端が赤で、減るにつれて安全な色から消えていく）。
func (t theme) bar(pct, cells, mark int, drain bool) string {
	eighths := pct * cells * 8 / 100
	full, rem := eighths/8, eighths%8
	if full >= cells {
		full, rem = cells, 0
	}
	// わずかな使用が空バーに見えないよう、0% 超なら必ず 1/8 は点灯させる
	if eighths == 0 && pct > 0 {
		rem = 1
	}

	var b strings.Builder
	last := ""
	for i := 0; i < cells; i++ {
		color, cell := t.track, blockTrack
		switch {
		case i == mark:
			color, cell = t.markColor(), blockMark
		case i < full || (i == full && rem > 0):
			pos := (2*i + 1) * 50 / cells
			if drain {
				pos = 100 - pos
			}
			color, cell = t.grad(pos), blockFull
			if t.down {
				color = t.gray
			}
			if i == full {
				cell = blockParts[rem-1]
			}
		}
		if color != last {
			b.WriteString(color)
			last = color
		}
		b.WriteString(cell)
	}
	return b.String() + t.reset
}
