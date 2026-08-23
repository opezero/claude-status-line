//go:build unix

package statusline

import (
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	rows, cols, xpixel, ypixel uint16
}

// terminalCols は端末の桁数を返す。取得できなければ 0。
//
// ステータスラインは標準出力をパイプで受け取られた状態で起動されるので、
// シェル版が使っていた tput cols は端末ではなく terminfo の既定値（多くは 80）
// を返してしまう。ここでは制御端末まで見て実際の桁数を取りにいく。
func terminalCols() int {
	for _, fd := range []uintptr{2, 1, 0} {
		if c := winsizeCols(fd); c > 0 {
			return c
		}
	}
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return 0
	}
	defer tty.Close()
	return winsizeCols(tty.Fd())
}

func winsizeCols(fd uintptr) int {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd,
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 {
		return 0
	}
	return int(ws.cols)
}
