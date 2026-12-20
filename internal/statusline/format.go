package statusline

import (
	"fmt"
	"strconv"
)

// fmtNum は 1234567 → "1.2M"、12345 → "12.3k"。
func fmtNum(n int64) string {
	switch {
	case n >= 1000000:
		return fmt.Sprintf("%d.%dM", n/1000000, (n%1000000)/100000)
	case n >= 1000:
		return fmt.Sprintf("%d.%dk", n/1000, (n%1000)/100)
	default:
		return strconv.FormatInt(n, 10)
	}
}

// fmtTokens はトークン数。桁が細かく揺れると目障りなので k 単位は整数で出す（42966 → "42k"）。
func fmtTokens(n int64) string {
	if n >= 1000 && n < 1000000 {
		return strconv.FormatInt(n/1000, 10) + "k"
	}
	return fmtNum(n)
}

// ctxLabel はコンテキスト長のラベル（1000000 → "1M"、200000 → "200k"）。
func ctxLabel(n int64) string {
	switch {
	case n%1000000 == 0:
		return fmt.Sprintf("%dM", n/1000000)
	case n%1000 == 0:
		return fmt.Sprintf("%dk", n/1000)
	default:
		return fmtNum(n)
	}
}

// until は未来の unix 時刻を残り時間に変換する。
func (t theme) until(reset, now int64) string {
	d := reset - now
	if d <= 0 {
		return t.l3 + "now" + t.reset
	}
	return t.span(d, t.l2, "")
}

// span は秒数を "2.5d" / "1.4h" / "12min" / "30s" にする。prefix は数値の前に付ける記号。
func (t theme) span(d int64, color, prefix string) string {
	switch {
	case d >= 86400:
		return t.unit(fmt.Sprintf("%s%d.%d", prefix, d/86400, (d%86400)*10/86400), color, "d")
	case d >= 3600:
		return t.unit(fmt.Sprintf("%s%d.%d", prefix, d/3600, (d%3600)*10/3600), color, "h")
	case d >= 60:
		return t.unit(prefix+strconv.FormatInt(d/60, 10), color, "min")
	default:
		return t.unit(prefix+strconv.FormatInt(d, 10), color, "s")
	}
}

// markOf は、枠のウィンドウのうち時間がどのマスまで過ぎたかを返す。分からなければ -1。
// remaining なら逆に、何マス分の時間が残っているかを返す（残量計用）。
func markOf(reset, window, now int64, cells int, remaining bool) int {
	left := reset - now
	if reset <= 0 || left > window {
		return -1
	}
	span := max(left, 0)
	if !remaining {
		span = window - span
	}
	return min(int(span*int64(cells)/window), cells-1)
}

// exhaustOf は、これまでの平均ペースで使い続けたとき枠が尽きるまでの秒数を返す。
//
// resets_at からウィンドウ内で何秒経過したかが逆算できるので、
// 「リセットより先に枠が尽きるか、尽きるならいつか」を状態ファイルなしで求められる。
// リセットまで持つとき、判定できないときは -1、すでに使い切っていれば 0 を返す。
func exhaustOf(pct int, reset, window, now int64) int64 {
	if reset <= 0 {
		return -1
	}
	elapsed := window - max(reset-now, 0)
	// 経過が浅いうちは推定が荒れるので判定しない（ウィンドウ外なら負になり、ここで弾かれる）
	if elapsed*10 < window {
		return -1
	}
	// 使用率が経過率以下なら、リセットまで持つ
	p := int64(pct)
	if p*window <= elapsed*100 {
		return -1
	}
	if p >= 100 {
		return 0
	}
	return (100 - p) * elapsed / p
}
