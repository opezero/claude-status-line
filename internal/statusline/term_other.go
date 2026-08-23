//go:build !unix

package statusline

// unix 以外では窓サイズを問い合わせない（呼び出し側が 80 桁として扱う）。
func terminalCols() int { return 0 }
