// Package statusline は Claude Code のステータスラインを組み立てる。
//
//	1行目: セッションの状態（モデル / コンテキスト / 経過時間 / effort）
//	2行目: 作業の場所と枠の残量（プロジェクト / Git / 差分 / レートリミット）
//
// 設計方針
//   - 色は「危険度」だけを表す。階層は明度（bold › 通常 › dim）で表現する
//   - バーは全て同じ文字体系。端数は 1/8 マス単位で描画する
//   - 平常時は静かに、閾値を超えたときだけ強調する
//   - 外部の状態ファイルは持たない（入力 JSON だけで完結する）
//   - 入力に無いレートリミット枠は 0% とみなさず、表示しない
package statusline

import (
	"bytes"
	"io"
	"os"
	"time"
)

// レートリミットの各枠の長さ（秒）。
const (
	fiveHourWindow = 5 * 60 * 60
	sevenDayWindow = 7 * 24 * 60 * 60
)

// Run は標準入力の JSON を読み、ステータスラインを標準出力へ書く。
// 入力が空だったり壊れていたりしたときは、黙って何も出さない（本体の表示を邪魔しない）。
func Run() {
	in, err := io.ReadAll(os.Stdin)
	if err != nil || len(bytes.TrimSpace(in)) == 0 {
		return
	}
	s, err := parse(in)
	if err != nil {
		return
	}

	// git は一番遅いので、行を組み立てている間に裏で走らせておく
	gitCh := make(chan gitInfo, 1)
	go func() { gitCh <- gitInfoFor(s.cwd) }()

	out := render(s, loadConfig(), newTheme(), terminalWidth(), time.Now().Unix(), <-gitCh)
	os.Stdout.WriteString(out)
}

// terminalWidth は端末の桁数。取得できなければ 80 桁とみなす。
func terminalWidth() int {
	cols := envInt("COLUMNS", 0)
	if cols < 20 {
		cols = terminalCols()
	}
	if cols < 20 {
		cols = 80
	}
	return cols
}
