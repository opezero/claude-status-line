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
	truecolor   bool
	noColor     bool
}

func newTheme() theme {
	if os.Getenv("NO_COLOR") != "" {
		return theme{noColor: true}
	}
	t := theme{reset: "\033[0m", bold: "\033[1m"}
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
	} else {
		t.l1 = "\033[97m"
		t.l2 = "\033[37m"
		t.l3 = "\033[90m"
		t.track = "\033[90m"
		t.ok = "\033[32m"
		t.warn = "\033[33m"
		t.bad = "\033[31m"
	}
	return t
}

// grad は使用率を systemGreen → Yellow → Orange → Red に写す。色は危険度だけを意味する。
func (t theme) grad(p int) string {
	if t.noColor {
		return ""
	}
	if !t.truecolor {
		switch {
		case p < 50:
			return "\033[32m"
		case p < 80:
			return "\033[33m"
		default:
			return "\033[31m"
		}
	}
	switch {
	case p < 50:
		return fmt.Sprintf("\033[38;2;%d;%d;%dm", 48+207*p/50, 209+5*p/50, 88-78*p/50)
	case p < 80:
		return fmt.Sprintf("\033[38;2;255;%d;10m", 214-55*(p-50)/30)
	default:
		return fmt.Sprintf("\033[38;2;255;%d;%dm", 159-90*(p-80)/20, 10+48*(p-80)/20)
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
)

// 1 マスを 1/8 刻みで埋めるための部分ブロック。
var blockParts = [7]string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// bar は 1 マス = 1/8 精度のバーを描く。
func (t theme) bar(pct, cells int) string {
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
	for i := 0; i < full; i++ {
		b.WriteString(blockFull)
	}
	if rem > 0 && full < cells {
		b.WriteString(blockParts[rem-1])
		full++
	}
	var track strings.Builder
	for i := full; i < cells; i++ {
		track.WriteString(blockTrack)
	}
	return t.grad(pct) + b.String() + t.track + track.String() + t.reset
}
