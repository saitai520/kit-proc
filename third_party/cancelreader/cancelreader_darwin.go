//go:build darwin
// +build darwin

package cancelreader

import "io"

// NewReader returns a reader and a cancel function.
// Darwin 27 起 kqueue EVFILT_READ 对 tty fd 不再送达可读事件(cat 直读可证)，
// 故 darwin 改走 select 实现(kqueue 路径见 cancelreader_bsd.go, 仅余 BSD)。
func NewReader(reader io.Reader) (CancelReader, error) {
	return newSelectCancelReader(reader)
}
