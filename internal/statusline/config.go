package statusline

import (
	"os"
	"strconv"
)

// 既定値は statusline.sh の「設定」ブロックと同じ。
// バイナリはスクリプトのように書き換えられないので、同名の環境変数で上書きできるようにしてある。
//
//	CTX_BAR_CELLS=8 USE_ICONS=0 claude-status-line
type config struct {
	ctxBarCells int  // コンテキストバーのマス数
	rlBarCells  int  // レートリミットバーのマス数
	rlSoloCells int  // 枠が 1 つだけのとき（Ultra など）のマス数。0 なら伸ばさない
	ctxWarn     int  // この % 以上でコンテキストを強調
	rlWarn      int  // この % 以上でレートリミットを強調
	projMaxLen  int  // プロジェクト名の最大表示幅
	useIcons    bool // false ならアイコンを出さない
}

func loadConfig() config {
	return config{
		ctxBarCells: envInt("CTX_BAR_CELLS", 12),
		rlBarCells:  envInt("RL_BAR_CELLS", 5),
		rlSoloCells: envInt("RL_SOLO_CELLS", 16),
		ctxWarn:     envInt("CTX_WARN", 90),
		rlWarn:      envInt("RL_WARN", 85),
		projMaxLen:  envInt("PROJ_MAXLEN", 24),
		useIcons:    envInt("USE_ICONS", 1) == 1,
	}
}

func envInt(name string, def int) int {
	n, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return def
	}
	return n
}

// アイコン（Nerd Fonts）。豆腐になる場合は USE_ICONS=0 で消せる。
const (
	iconModel = "" // robot
	iconProj  = "" // folder
	iconGit   = "" // powerline branch
	iconTime  = "" // clock
)

// icons は表示に使うアイコン一式。useIcons が false なら全て空文字になる。
type icons struct {
	model, proj, git, time string
}

func (c config) icons() icons {
	if !c.useIcons {
		return icons{}
	}
	return icons{model: iconModel, proj: iconProj, git: iconGit, time: iconTime}
}
