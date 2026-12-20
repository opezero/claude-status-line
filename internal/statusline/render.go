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
	// バーを伸ばせる幅は、短いブランチ名（main）を基準に、それより長い分を差し引いて判断する
	switch room := cols - max(displayWidth(git.branch)-4, 0); {
	case room < 72:
		cfg.rlSoloCells = 0
	case room < 80:
		cfg.rlSoloCells = min(cfg.rlSoloCells, 8)
	}
	ic := cfg.icons()
	// SEED ではキャッシュの失効をフェイズシフトダウンに見立て、バーの色を落とす
	t.down = t.seed && s.cacheCold

	var b strings.Builder
	b.WriteString(line1(s, cfg, t, ic, cols, showEffort))
	b.WriteByte('\n')
	b.WriteString(line2(s, cfg, t, ic, now, git, showDiff, showReset))
	b.WriteByte('\n')
	return b.String()
}

// ==================================================================
// 1行目: モデル / コンテキスト / 経過時間 / effort
// ==================================================================
func line1(s state, cfg config, t theme, ic icons, cols int, showEffort bool) string {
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

	// SEED では、最初の応答が来るまで空のバーの代わりに OS の起動画面を出す
	if t.seed && s.ctxTokens == 0 {
		b.WriteString("  " + t.boot(cols))
		return b.String()
	}

	b.WriteString("  " + t.bar(s.ctxPct, cfg.ctxBarCells, -1, false) + " " +
		t.emphasis(s.ctxPct, cfg.ctxWarn) + t.numColor(s.ctxPct) + strconv.Itoa(s.ctxPct) + t.l3 + "%" + t.reset)

	// 使用率の分母は自動圧縮が走る位置で、コンテキスト長とは限らない。実数を添えて誤読を防ぐ。
	// キャッシュが失効していると次の 1 回でこの量をまるごと書き直すので、そのときだけ警告色にする
	if s.ctxTokens > 0 {
		if s.cacheCold {
			label := " cold"
			if t.seed {
				label = " PS DOWN"
			}
			b.WriteString(" " + t.warn + fmtTokens(s.ctxTokens) + label + t.reset)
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

	if mode := t.modeLabel(s); mode != "" && showEffort {
		b.WriteString("  " + t.l3 + mode + t.reset)
	}
	return b.String()
}

// modeLabel は effort / thinking / fast mode をまとめた表示（"xhigh+think fast"）。
func (t theme) modeLabel(s state) string {
	mode := s.effort
	if s.thinking {
		mode += "+think"
	}
	if s.fast {
		if mode != "" {
			mode += " "
		}
		if t.seed {
			mode += t.bold + t.blue + "S" + t.l1 + "E" + t.gold + "E" + t.bad + "D"
		} else {
			mode += "fast"
		}
	}
	return mode
}

// boot は SEED の OS 起動画面。頭文字だけを強調して G.U.N.D.A.M. と読ませる。
func (t theme) boot(cols int) string {
	if cols < 80 {
		return t.bold + t.bad + "G.U.N.D.A.M." + t.reset
	}
	words := []string{"General", "Unilateral", "Neuro-link", "Dispersive", "Autonomic", "Maneuver"}
	for i, w := range words {
		words[i] = t.bold + t.bad + w[:1] + t.reset + t.l3 + w[1:]
	}
	return strings.Join(words, " ") + t.reset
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

	// 枠が 1 つだけなら、空いた幅でバーを伸ばし、経過位置の目印を置く
	// SEED ではさらに、使用率ではなく残りエネルギー（EN）の計器として描く
	mark5, mark7, gauge := -1, -1, false
	if !(s.rl5.known && s.rl7.known) {
		gauge = t.seed
		if cfg.rlSoloCells > 0 {
			cfg.rlBarCells = cfg.rlSoloCells
			mark5 = markOf(s.rl5.reset, fiveHourWindow, now, cfg.rlBarCells, gauge)
			mark7 = markOf(s.rl7.reset, sevenDayWindow, now, cfg.rlBarCells, gauge)
		}
	}

	sep := "   "
	if s.rl5.known {
		b.WriteString(sep + rateLimitPart(t, cfg, "5h", s.rl5, mark5, gauge, left5, now, showReset))
		sep = "  "
	}
	if s.rl7.known {
		b.WriteString(sep + rateLimitPart(t, cfg, "7d", s.rl7, mark7, gauge, left7, now, showReset))
	}
	return b.String()
}

// rateLimitPart はレートリミット 1 枠分（コンテキストと同じバー言語で描く）。
func rateLimitPart(t theme, cfg config, label string, w window, mark int, gauge bool, left, now int64, showReset bool) string {
	shown := w.pct
	if gauge {
		label, shown = "EN", max(100-w.pct, 0)
	}
	var b strings.Builder
	b.WriteString(t.l3 + label + t.reset + " " + t.bar(shown, cfg.rlBarCells, mark, gauge) + " ")
	b.WriteString(t.emphasis(w.pct, cfg.rlWarn) + t.numColor(w.pct) + strconv.Itoa(shown) + t.l3 + "%" + t.reset)

	if (showReset || w.pct >= cfg.rlWarn) && w.reset > 0 {
		b.WriteString(" " + t.until(w.reset, now))
	}
	// 使い切ったあとはリセットまでの時間だけが意味を持つので、0 のときは出さない
	if left > 0 {
		b.WriteString(" " + t.span(left, t.bad, "!"))
	}
	return b.String()
}
