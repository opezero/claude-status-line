package statusline

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// git の呼び出しが詰まってもステータスラインを止めないための上限。
const gitTimeout = 3 * time.Second

type gitInfo struct {
	branch string
	dirty  bool
	inRepo bool
}

// gitInfoFor は cwd の Git 状態を調べる。
//
// status --porcelain が一番遅いので、rev-parse / branch と同時に走らせて
// 待ち時間を重ねる。--no-optional-locks を付けているのは、ステータスラインの
// 更新が利用者の git 操作と index.lock を奪い合わないようにするため。
func gitInfoFor(dir string) gitInfo {
	if dir == "" {
		return gitInfo{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()

	var (
		wg     sync.WaitGroup
		info   gitInfo
		branch string
		status string
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		// 出力ではなく終了コードだけを見る（.git 配下にいると "false" を返すが、
		// シェル版もこれを「リポジトリ内」として扱っていた）
		_, err := runGit(ctx, dir, "rev-parse", "--is-inside-work-tree")
		info.inRepo = err == nil
	}()
	go func() {
		defer wg.Done()
		branch, _ = runGit(ctx, dir, "branch", "--show-current")
	}()
	go func() {
		defer wg.Done()
		status, _ = runGit(ctx, dir, "--no-optional-locks", "status", "--porcelain")
	}()
	wg.Wait()

	if !info.inRepo {
		return gitInfo{}
	}
	info.branch = branch
	if info.branch == "" {
		// detached HEAD なら短縮ハッシュで代用する
		info.branch, _ = runGit(ctx, dir, "rev-parse", "--short", "HEAD")
	}
	info.dirty = status != ""
	return info
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}
