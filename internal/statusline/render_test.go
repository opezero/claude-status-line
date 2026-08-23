package statusline

import (
	"strings"
	"testing"
)

// 時刻と Git を固定して 2 行まるごとを突き合わせる。
// 色を消しているのは、桁と区切りの取り方を読める形で残しておくため。
const testNow = 1_700_000_000

func testConfig() config {
	return config{ctxBarCells: 12, rlBarCells: 5, ctxWarn: 90, rlWarn: 85, projMaxLen: 24, useIcons: false}
}

func mustParse(t *testing.T, in string) state {
	t.Helper()
	s, err := parse([]byte(in))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return s
}

const normalInput = `{
  "model": {"display_name": "Opus 5 (1M context)"},
  "context_window": {"context_window_size": 1000000, "used_percentage": 37},
  "cost": {"total_duration_ms": 5040000, "total_lines_added": 142, "total_lines_removed": 18},
  "effort": {"level": "xhigh"},
  "thinking": {"enabled": true},
  "workspace": {"repo": {"name": "claude-status-line"}},
  "rate_limits": {
    "five_hour": {"used_percentage": 42, "resets_at": 1700005400},
    "seven_day": {"used_percentage": 8, "resets_at": 1700440000}
  }
}`

// リセットまでに枠が尽きるペース（5h 枠が 2.9 倍速）
const warningInput = `{
  "model": {"display_name": "Opus 5 (1M context)"},
  "context_window": {"context_window_size": 1000000, "used_percentage": 52},
  "cost": {"total_duration_ms": 7200000, "total_lines_added": 142, "total_lines_removed": 18},
  "effort": {"level": "xhigh"},
  "thinking": {"enabled": true},
  "workspace": {"repo": {"name": "claude-status-line"}},
  "rate_limits": {
    "five_hour": {"used_percentage": 88, "resets_at": 1700012600},
    "seven_day": {"used_percentage": 44, "resets_at": 1700120000}
  }
}`

func TestRender(t *testing.T) {
	git := gitInfo{branch: "main", dirty: true, inRepo: true}
	cases := []struct {
		name  string
		input string
		cols  int
		want  string
	}{
		{
			name:  "平常時",
			input: normalInput,
			cols:  120,
			want: "Opus 5 1M  ████▍─────── 37%  1.4h  xhigh+think\n" +
				"claude-status-line main*  +142/-18   5h ██─── 42% 1.5h  7d ▍──── 8% 5.0d\n",
		},
		{
			// 警告が出た枠に視線を集めるため、差分表示は引っ込む
			name:  "枯渇ペース警告",
			input: warningInput,
			cols:  120,
			want: "Opus 5 1M  ██████▏───── 52%  2h  xhigh+think\n" +
				"claude-status-line main*   5h ████▍ 88% 3.5h !2.9x  7d ██▏── 44% 1.3d\n",
		},
		{
			// 72 桁未満ではリセットまでの残り時間を落とす
			name:  "狭い端末 (70)",
			input: normalInput,
			cols:  70,
			want: "Opus 5 1M  ████▍─────── 37%  1.4h  xhigh+think\n" +
				"claude-status-line main*  +142/-18   5h ██─── 42%  7d ▍──── 8%\n",
		},
		{
			// 52 桁未満では差分とアイコンを落とし、バーとプロジェクト名を詰める
			name:  "狭い端末 (50)",
			input: normalInput,
			cols:  50,
			want: "Opus 5 1M  ██▏─── 37%  1.4h\n" +
				"claude-stat… main*   5h █▎─ 42%  7d ▏── 8%\n",
		},
	}
	for _, c := range cases {
		got := render(mustParse(t, c.input), testConfig(), theme{noColor: true}, c.cols, testNow, git)
		if got != c.want {
			t.Errorf("%s:\n got:\n%s want:\n%s", c.name, got, c.want)
		}
	}
}

func TestRenderOutsideRepo(t *testing.T) {
	got := render(mustParse(t, normalInput), testConfig(), theme{noColor: true}, 120, testNow, gitInfo{})
	want := "Opus 5 1M  ████▍─────── 37%  1.4h  xhigh+think\n" +
		"claude-status-line  +142/-18   5h ██─── 42% 1.5h  7d ▍──── 8% 5.0d\n"
	if got != want {
		t.Errorf("got:\n%s want:\n%s", got, want)
	}
}

// 日本語を含むプロジェクト名は文字数ではなく表示幅で詰める（シェル版との意図的な差）。
func TestRenderWideProjectName(t *testing.T) {
	const proj = "ステータスライン表示ツール" // 13 文字 = 26 桁
	if displayWidth(proj) <= 24 {
		t.Fatalf("前提が崩れている: %q の表示幅は %d", proj, displayWidth(proj))
	}
	in := `{"model":{"display_name":"Opus 5"},"workspace":{"repo":{"name":"` + proj + `"}}}`
	got := render(mustParse(t, in), testConfig(), theme{noColor: true}, 120, testNow, gitInfo{})
	if !strings.Contains(got, "ステータスライン表示ツ…") {
		t.Errorf("表示幅で詰められていない:\n%s", got)
	}
}
