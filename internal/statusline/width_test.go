package statusline

import "testing"

func TestDisplayWidth(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"claude-status-line", 18},
		{"日本語", 6},
		{"ステータスライン", 16},
		{"混在mix", 7},
		{"한글", 4},
		{"café", 4},
		{"cafe\u0301", 4}, // 結合文字は 0 桁
	}
	for _, c := range cases {
		if got := displayWidth(c.in); got != c.want {
			t.Errorf("displayWidth(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"claude-status-line", 24, "claude-status-line"},
		{"very-long-project-name-here", 24, "very-long-project-name-…"},
		{"short", 3, "sh…"},
		{"日本語プロジェクト", 24, "日本語プロジェクト"},
		{"日本語プロジェクト名です", 12, "日本語プロ…"}, // 幅で切る（文字数ではない）
	}
	for _, c := range cases {
		got := truncate(c.in, c.max)
		if got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
		if w := displayWidth(got); w > c.max {
			t.Errorf("truncate(%q, %d) の表示幅が %d 桁で上限を超えた", c.in, c.max, w)
		}
	}
}
