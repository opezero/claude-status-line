package statusline

import (
	"strconv"
	"strings"
)

func render(s state, cfg config, t theme, cols int, now int64, git gitInfo) string {
	// 狭い端末では順に情報を落としていく
	showReset, showDiff, showEffort := true, true, true
	if cols < 72 {
		showReset = false
	}
	if cols < 62 {
		showEffort = false
		cfg.ctxBarCells, cfg.rlBarCells, cfg.projMaxLen = 8, 4, 14
	}
	if cols < 52 {
		showDiff = false
		cfg.ctxBarCells, cfg.rlBarCells, cfg.projMaxLen = 6, 3, 12
		cfg.useIcons = false
	}
	ic := cfg.icons()

	var b strings.Builder
	b.WriteString(line1(s, cfg, t, ic, showEffort))
	b.WriteByte('\n')
	b.WriteString(line2(s, cfg, t, ic, now, git, showDiff, showReset))
	b.WriteByte('\n')
	return b.String()
}

// ==================================================================
// 1行目: モデル / コンテキスト / 経過時間 / effort
// ==================================================================
func line1(s state, cfg config, t theme, ic icons, showEffort bool) string {
	// モデル名から括弧書きを落とす（"Opus 5 (1M context)" → "Opus 5"）
	model := s.model
	if i := strings.Index(model, " ("); i >= 0 {
		model = model[:i]
	}

	var b strings.Builder
	if ic.model != "" {
		b.WriteString(t.l2 + ic.model + t.reset + " ")
	}
	b.WriteString(t.bold + t.l1 + model + t.reset + " " + t.l3 + ctxLabel(s.ctxSize) + t.reset)
	b.WriteString("  " + t.bar(s.ctxPct, cfg.ctxBarCells) + " " +
		t.emphasis(s.ctxPct, cfg.ctxWarn) + t.grad(s.ctxPct) + strconv.Itoa(s.ctxPct) + t.l3 + "%" + t.reset)

	// 使用率の分母は自動圧縮が走る位置で、コンテキスト長とは限らない。実数を添えて誤読を防ぐ。
	// キャッシュが失効していると次の 1 回でこの量をまるごと書き直すので、そのときだけ警告色にする
	if s.ctxTokens > 0 {
		if s.cacheCold {
			b.WriteString(" " + t.warn + fmtTokens(s.ctxTokens) + " cold" + t.reset)
		} else {
			b.WriteString(" " + t.l3 + fmtTokens(s.ctxTokens) + t.reset)
		}
	}

	if s.elapsed != "" {
		b.WriteString("  ")
		if ic.time != "" {
			b.WriteString(t.l3 + ic.time + t.reset + " ")
		}
		// 数値と単位を分ける（"1.4h" → 1.4 は副要素、h は三次要素）
		num, unit := splitElapsed(s.elapsed)
		b.WriteString(t.l2 + num + t.l3 + unit + t.reset)
	}

	if mode := modeLabel(s); mode != "" && showEffort {
		b.WriteString("  " + t.l3 + mode + t.reset)
	}
	return b.String()
}

// modeLabel は effort / thinking / fast mode をまとめた表示（"xhigh+think fast"）。
func modeLabel(s state) string {
	mode := s.effort
	if s.thinking {
		mode += "+think"
	}
	if s.fast {
		if mode != "" {
			mode += " "
		}
		mode += "fast"
	}
	return mode
}

// ==================================================================
// 2行目: プロジェクト / Git / 差分 / レートリミット
// ==================================================================
func line2(s state, cfg config, t theme, ic icons, now int64, git gitInfo, showDiff, showReset bool) string {
	left5 := exhaustOf(s.rl5.pct, s.rl5.reset, fiveHourWindow, now)
	left7 := exhaustOf(s.rl7.pct, s.rl7.reset, sevenDayWindow, now)

	// 枯渇ペースの警告が出るときは、そちらに視線を集めるため差分表示を譲る。
	// 両方の枠で警告が出る最悪ケースはプロジェクト名も詰めて 80 桁に収める。
	warns := 0
	if left5 >= 0 {
		warns++
	}
	if left7 >= 0 {
		warns++
	}
	if warns >= 1 {
		showDiff = false
	}
	if warns >= 2 {
		cfg.projMaxLen = 12
	}

	var b strings.Builder
	proj := truncate(s.proj, cfg.projMaxLen)
	if ic.proj != "" && proj != "" {
		b.WriteString(t.l3 + ic.proj + t.reset + " ")
	}
	b.WriteString(t.l1 + proj + t.reset)

	if git.inRepo {
		icon := ""
		if ic.git != "" {
			icon = ic.git + " "
		}
		if git.dirty {
			b.WriteString(" " + t.warn + icon + git.branch + "*" + t.reset)
		} else {
			b.WriteString(" " + t.ok + icon + git.branch + t.reset)
		}
	}

	if showDiff && (s.linesAdd > 0 || s.linesDel > 0) {
		b.WriteString("  " + t.ok + "+" + strconv.FormatInt(s.linesAdd, 10) +
			t.l3 + "/" + t.bad + "-" + strconv.FormatInt(s.linesDel, 10) + t.reset)
	}

	sep := "   "
	if s.rl5.known {
		b.WriteString(sep + rateLimitPart(t, cfg, "5h", s.rl5, left5, now, showReset))
		sep = "  "
	}
	if s.rl7.known {
		b.WriteString(sep + rateLimitPart(t, cfg, "7d", s.rl7, left7, now, showReset))
	}
	return b.String()
}

// rateLimitPart はレートリミット 1 枠分（コンテキストと同じバー言語で描く）。
func rateLimitPart(t theme, cfg config, label string, w window, left, now int64, showReset bool) string {
	var b strings.Builder
	b.WriteString(t.l3 + label + t.reset + " " + t.bar(w.pct, cfg.rlBarCells) + " ")
	b.WriteString(t.emphasis(w.pct, cfg.rlWarn) + t.grad(w.pct) + strconv.Itoa(w.pct) + t.l3 + "%" + t.reset)

	if (showReset || w.pct >= cfg.rlWarn) && w.reset > 0 {
		b.WriteString(" " + t.until(w.reset, now))
	}
	// 使い切ったあとはリセットまでの時間だけが意味を持つので、0 のときは出さない
	if left > 0 {
		b.WriteString(" " + t.span(left, t.bad, "!"))
	}
	return b.String()
}
