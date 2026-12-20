package statusline

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// payload は Claude Code が標準入力に流し込む JSON。
// 「キーが無い」と「値が null」と「値が false」を区別する必要があるため、
// 全てポインタで受ける（jq の // 演算子は null と false のときだけ右辺に落ちる）。
type payload struct {
	Model struct {
		DisplayName *string `json:"display_name"`
	} `json:"model"`
	ContextWindow struct {
		ContextWindowSize *float64 `json:"context_window_size"`
		UsedPercentage    *float64 `json:"used_percentage"`
		TotalInputTokens  *float64 `json:"total_input_tokens"`
	} `json:"context_window"`
	PromptCache struct {
		Warm                *bool    `json:"warm"`
		CachingObserved     *bool    `json:"caching_observed"`
		RecacheTokensIfCold *float64 `json:"recache_tokens_if_cold"`
	} `json:"prompt_cache"`
	Cost struct {
		TotalDurationMs   *float64 `json:"total_duration_ms"`
		TotalLinesAdded   *float64 `json:"total_lines_added"`
		TotalLinesRemoved *float64 `json:"total_lines_removed"`
	} `json:"cost"`
	Effort struct {
		Level *string `json:"level"`
	} `json:"effort"`
	Thinking struct {
		Enabled *bool `json:"enabled"`
	} `json:"thinking"`
	FastMode  *bool `json:"fast_mode"`
	Workspace struct {
		Repo struct {
			Name *string `json:"name"`
		} `json:"repo"`
		ProjectDir *string `json:"project_dir"`
		CurrentDir *string `json:"current_dir"`
	} `json:"workspace"`
	Cwd        *string `json:"cwd"`
	RateLimits struct {
		FiveHour rateLimit `json:"five_hour"`
		SevenDay rateLimit `json:"seven_day"`
	} `json:"rate_limits"`
}

type rateLimit struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       *float64 `json:"resets_at"`
}

// window はレートリミットの 1 枠分。
//
// 枠は個別に欠けうる（初回応答の前、リセット直後、5 時間枠の無い Ultra プランなど）。
// 0% と区別するため、入力に無かった枠は known を false にして表示しない。
type window struct {
	known bool
	pct   int   // 使用率（% / 四捨五入済み）
	reset int64 // リセット時刻（unix 秒）。0 なら不明
}

// state は描画に必要な値だけを取り出したもの。
type state struct {
	model     string
	ctxSize   int64
	ctxPct    int    // 自動圧縮が走る位置までの使用率（自動圧縮が無効なら ctxSize に対する率）
	ctxTokens int64  // コンテキストに載っている実トークン数。初回応答の前は 0
	cacheCold bool   // キャッシュが失効済みで、次の 1 回で ctxTokens をほぼ書き直す
	elapsed   string // "1.4h" / "13min" / "42s"。1 秒未満なら空
	linesAdd  int64
	linesDel  int64
	effort    string
	thinking  bool
	fast      bool
	proj      string
	cwd       string
	rl5       window
	rl7       window
}

func parse(b []byte) (state, error) {
	// jq と同じく先頭の 1 値だけを読む（後ろに何か続いていても描画は続ける）
	var p payload
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&p); err != nil {
		return state{}, err
	}

	s := state{
		model:     strOr(p.Model.DisplayName, "?"),
		ctxSize:   int64(math.Floor(numOr(p.ContextWindow.ContextWindowSize, 200000))),
		ctxPct:    roundPct(numOr(p.ContextWindow.UsedPercentage, 0)),
		elapsed:   formatElapsed(numOr(p.Cost.TotalDurationMs, 0)),
		ctxTokens: int64(math.Floor(numOr(p.ContextWindow.TotalInputTokens, 0))),
		linesAdd:  int64(math.Floor(numOr(p.Cost.TotalLinesAdded, 0))),
		linesDel:  int64(math.Floor(numOr(p.Cost.TotalLinesRemoved, 0))),
		effort:    strOr(p.Effort.Level, ""),
		thinking:  boolOr(p.Thinking.Enabled),
		fast:      boolOr(p.FastMode),
		cwd:       firstStr(p.Cwd, p.Workspace.CurrentDir),
		rl5:       newWindow(p.RateLimits.FiveHour),
		rl7:       newWindow(p.RateLimits.SevenDay),
	}

	// caching_observed が false ならキャッシュ自体が使われていないので、失効とは呼ばない
	c := p.PromptCache
	s.cacheCold = boolOr(c.CachingObserved) && c.Warm != nil && !*c.Warm && numOr(c.RecacheTokensIfCold, 0) > 0

	// プロジェクト名はリポジトリ名優先、無ければ project_dir か cwd の末尾。
	if p.Workspace.Repo.Name != nil {
		s.proj = *p.Workspace.Repo.Name
	} else {
		s.proj = lastSegment(firstStr(p.Workspace.ProjectDir, p.Cwd))
	}
	return s, nil
}

func newWindow(r rateLimit) window {
	return window{
		known: r.UsedPercentage != nil,
		pct:   roundPct(numOr(r.UsedPercentage, 0)),
		reset: int64(math.Floor(numOr(r.ResetsAt, 0))),
	}
}

func strOr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

func firstStr(ps ...*string) string {
	for _, p := range ps {
		if p != nil {
			return *p
		}
	}
	return ""
}

func numOr(p *float64, def float64) float64 {
	if p == nil {
		return def
	}
	return *p
}

func boolOr(p *bool) bool {
	return p != nil && *p
}

// lastSegment は "/a/b/c" → "c"。末尾がスラッシュなら空文字（jq の split|last と同じ）。
func lastSegment(path string) string {
	if path == "" {
		return ""
	}
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// roundPct は printf '%.0f' と同じ丸め（偶数丸め）で整数化する。
func roundPct(v float64) int {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	n, err := strconv.ParseInt(strconv.FormatFloat(v, 'f', 0, 64), 10, 64)
	if err != nil {
		return 0
	}
	return int(n)
}

// formatElapsed は経過ミリ秒を "1.4h" / "13min" / "42s" にする。1 秒未満は空。
func formatElapsed(ms float64) string {
	if !(ms >= 1000) {
		return ""
	}
	sec := ms / 1000
	switch {
	case sec >= 3600:
		// 0.1 時間刻みに丸める。2.0h は "2h" と出す
		h := math.Round(sec/360) / 10
		return strconv.FormatFloat(h, 'f', -1, 64) + "h"
	case sec >= 60:
		return strconv.FormatInt(int64(math.Floor(sec/60)), 10) + "min"
	default:
		return strconv.FormatInt(int64(math.Floor(sec)), 10) + "s"
	}
}

// splitElapsed は "1.4h" を数値部と単位部に割る（単位は一段落として描くため）。
func splitElapsed(s string) (num, unit string) {
	last := -1
	for i, r := range s {
		if r >= '0' && r <= '9' {
			last = i
		}
	}
	return s[:last+1], s[last+1:]
}
