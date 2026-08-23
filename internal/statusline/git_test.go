package statusline

import (
	"os"
	"os/exec"
	"testing"
)

func TestGitInfoFor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git が無いので飛ばす")
	}

	if got := gitInfoFor(""); got.inRepo {
		t.Errorf("cwd が空なのにリポジトリ扱いになった: %+v", got)
	}
	if got := gitInfoFor(t.TempDir()); got.inRepo {
		t.Errorf("リポジトリ外なのにリポジトリ扱いになった: %+v", got)
	}

	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-b", "trunk"},
		{"-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "--allow-empty", "-m", "first"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	got := gitInfoFor(dir)
	if !got.inRepo || got.branch != "trunk" || got.dirty {
		t.Errorf("クリーンなリポジトリ: %+v", got)
	}

	if err := os.WriteFile(dir+"/dirty.txt", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := gitInfoFor(dir); !got.dirty {
		t.Errorf("未追跡ファイルがあるのに clean 扱いになった: %+v", got)
	}
}
