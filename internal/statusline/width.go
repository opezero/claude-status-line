package statusline

import "unicode/utf8"

// 端末上の表示幅を数える。シェル版の ${#s} は文字数しか数えられず、
// 日本語を含むリポジトリ名で桁が溢れて折り返していた。ここでは East Asian
// Wide/Fullwidth を 2 桁、結合文字とゼロ幅文字を 0 桁として扱う。

// 2 桁を占める符号位置（Unicode EastAsianWidth の W と F）。
var wideRanges = [...][2]rune{
	{0x1100, 0x115F},   // ハングル字母（初声）
	{0x2E80, 0x303E},   // CJK 部首補助 〜 CJK 記号
	{0x3041, 0x33FF},   // かな 〜 CJK 互換
	{0x3400, 0x4DBF},   // CJK 統合漢字拡張 A
	{0x4E00, 0x9FFF},   // CJK 統合漢字
	{0xA000, 0xA4CF},   // イ文字
	{0xA960, 0xA97F},   // ハングル字母拡張 A
	{0xAC00, 0xD7A3},   // ハングル音節
	{0xF900, 0xFAFF},   // CJK 互換漢字
	{0xFE10, 0xFE19},   // 縦書き用句読点
	{0xFE30, 0xFE6F},   // CJK 互換形・小字形
	{0xFF00, 0xFF60},   // 全角形
	{0xFFE0, 0xFFE6},   // 全角記号
	{0x1F300, 0x1F64F}, // 絵文字・顔文字
	{0x1F900, 0x1F9FF}, // 補助絵文字
	{0x20000, 0x2FFFD}, // CJK 統合漢字拡張 B 以降
	{0x30000, 0x3FFFD},
}

// 0 桁の符号位置（結合文字・ゼロ幅・異体字セレクタ）。
var zeroRanges = [...][2]rune{
	{0x0300, 0x036F},   // 結合ダイアクリティカルマーク
	{0x0483, 0x0489},   // 結合キリル文字
	{0x0591, 0x05BD},   // ヘブライ語アクセント
	{0x0610, 0x061A},   // アラビア語記号
	{0x064B, 0x065F},   // アラビア語母音記号
	{0x0E31, 0x0E31},   // タイ語母音記号
	{0x0E34, 0x0E3A},   // タイ語母音記号
	{0x200B, 0x200F},   // ゼロ幅スペース・方向制御
	{0x3099, 0x309A},   // 結合濁点・半濁点
	{0xFE00, 0xFE0F},   // 異体字セレクタ
	{0xFEFF, 0xFEFF},   // BOM
	{0xE0100, 0xE01EF}, // 異体字セレクタ補助
}

func inRanges(r rune, ranges [][2]rune) bool {
	lo, hi := 0, len(ranges)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		switch {
		case r < ranges[mid][0]:
			hi = mid - 1
		case r > ranges[mid][1]:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

// runeWidth は 1 文字が占める桁数を返す。
func runeWidth(r rune) int {
	switch {
	case r < 0x20 || (r >= 0x7F && r < 0xA0): // 制御文字
		return 0
	case r < 0x300: // ASCII とラテン補助は必ず 1 桁
		return 1
	case inRanges(r, zeroRanges[:]):
		return 0
	case inRanges(r, wideRanges[:]):
		return 2
	default:
		return 1
	}
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

// truncate は表示幅が max を超える文字列を max 桁に収める（末尾は … になる）。
func truncate(s string, max int) string {
	if max <= 0 || displayWidth(s) <= max {
		return s
	}
	limit := max - 1 // … の 1 桁を空けておく
	w, cut := 0, 0
	for i, r := range s {
		rw := runeWidth(r)
		if w+rw > limit {
			cut = i
			break
		}
		w += rw
		cut = i + utf8.RuneLen(r)
	}
	return s[:cut] + "…"
}
