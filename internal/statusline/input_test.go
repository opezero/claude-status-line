package statusline

import "testing"

func TestParseDefaults(t *testing.T) {
	s, err := parse([]byte(`{}`))
	if err != nil {
		t.Fatalf("空の JSON で失敗した: %v", err)
	}
	if s.model != "?" {
		t.Errorf("model = %q, want %q", s.model, "?")
	}
	if s.ctxSize != 200000 {
		t.Errorf("ctxSize = %d, want 200000", s.ctxSize)
	}
	if s.ctxPct != 0 || s.elapsed != "" || s.proj != "" || s.cwd != "" {
		t.Errorf("既定値が想定と違う: %+v", s)
	}
}

func TestParseRejectsBrokenJSON(t *testing.T) {
	if _, err := parse([]byte(`{"model":`)); err == nil {
		t.Error("壊れた JSON がエラーにならなかった")
	}
}

func TestParseIgnoresTrailingGarbage(t *testing.T) {
	// jq は先頭の 1 値だけ読んで描画するので、そこに合わせている
	s, err := parse([]byte(`{"model":{"display_name":"Opus 5"}} )`))
	if err != nil {
		t.Fatalf("後続のゴミで失敗した: %v", err)
	}
	if s.model != "Opus 5" {
		t.Errorf("model = %q", s.model)
	}
}

func TestParseProjectName(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"リポジトリ名を優先", `{"workspace":{"repo":{"name":"repo"},"project_dir":"/a/b"},"cwd":"/c/d"}`, "repo"},
		{"project_dir の末尾", `{"workspace":{"project_dir":"/a/b"},"cwd":"/c/d"}`, "b"},
		{"cwd の末尾", `{"cwd":"/c/d"}`, "d"},
		{"末尾スラッシュ", `{"cwd":"/c/d/"}`, ""},
		{"スラッシュなし", `{"cwd":"d"}`, "d"},
		{"空のリポジトリ名は尊重する", `{"workspace":{"repo":{"name":""},"project_dir":"/a/b"}}`, ""},
	}
	for _, c := range cases {
		s, err := parse([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if s.proj != c.want {
			t.Errorf("%s: proj = %q, want %q", c.name, s.proj, c.want)
		}
	}
}

func TestParsePremium(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"context_window 側", `{"context_window":{"exceeds_200k_tokens":true}}`, true},
		{"トップレベルへのフォールバック", `{"context_window":{"exceeds_200k_tokens":false},"exceeds_200k_tokens":true}`, true},
		{"どちらも false", `{"context_window":{"exceeds_200k_tokens":false},"exceeds_200k_tokens":false}`, false},
		{"指定なし", `{}`, false},
	}
	for _, c := range cases {
		s, err := parse([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if s.premium != c.want {
			t.Errorf("%s: premium = %v, want %v", c.name, s.premium, c.want)
		}
	}
}

func TestRoundPct(t *testing.T) {
	// printf '%.0f' と同じ偶数丸め
	cases := []struct {
		in   float64
		want int
	}{
		{0, 0},
		{0.4, 0},
		{0.5, 0},
		{1.5, 2},
		{49.5, 50},
		{50.5, 50},
		{37.4, 37},
		{99.6, 100},
	}
	for _, c := range cases {
		if got := roundPct(c.in); got != c.want {
			t.Errorf("roundPct(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestModeLabel(t *testing.T) {
	cases := []struct {
		name string
		s    state
		want string
	}{
		{"なし", state{}, ""},
		{"effort のみ", state{effort: "xhigh"}, "xhigh"},
		{"effort + thinking", state{effort: "xhigh", thinking: true}, "xhigh+think"},
		{"thinking のみ", state{thinking: true}, "+think"},
		{"fast のみ", state{fast: true}, "fast"},
		{"全部", state{effort: "low", thinking: true, fast: true}, "low+think fast"},
	}
	for _, c := range cases {
		if got := modeLabel(c.s); got != c.want {
			t.Errorf("%s: modeLabel = %q, want %q", c.name, got, c.want)
		}
	}
}
