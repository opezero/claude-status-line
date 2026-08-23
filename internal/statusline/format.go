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
	switch {
	case d <= 0:
		return t.l3 + "now" + t.reset
	case d >= 86400:
		return t.unit(fmt.Sprintf("%d.%d", d/86400, (d%86400)*10/86400), t.l2, "d")
	case d >= 3600:
		return t.unit(fmt.Sprintf("%d.%d", d/3600, (d%3600)*10/3600), t.l2, "h")
	case d >= 60:
		return t.unit(strconv.FormatInt(d/60, 10), t.l2, "min")
	default:
		return t.unit(strconv.FormatInt(d, 10), t.l2, "s")
	}
}

// paceOf は「ペース比 = 使用率 ÷ 枠のウィンドウ内経過率」を 100 倍スケールの整数で返す。
//
// resets_at からウィンドウ内で何秒経過したかが逆算できるので、
// 「今のペースでリセットまでに枠を使い切るか」を状態ファイルなしで判定できる。
// 100 = リセット時点でちょうど使い切る / 100 超 = リセット前に枯渇する。
// 判定できないときは 0 を返す。
func paceOf(pct int, reset, window, now int64) int {
	if reset <= 0 {
		return 0
	}
	left := reset - now
	if left < 0 {
		left = 0
	}
	if left > window {
		return 0
	}
	elapsedX100 := (window - left) * 10000 / window
	// 経過が浅いうちは推定が荒れるので判定しない
	if elapsedX100 < 1000 {
		return 0
	}
	return int(int64(pct) * 10000 / elapsedX100)
}

// fmtPace は 290 → "2.9"（ペース比の表示用）。
func fmtPace(pace int) string {
	return fmt.Sprintf("%d.%d", pace/100, (pace%100)/10)
}
