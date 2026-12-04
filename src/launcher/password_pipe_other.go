//go:build !windows

package launcher

import "errors"

type passwordPipe struct{ name string }

func newPasswordPipe() (*passwordPipe, error) {
	return nil, errors.New("named pipe đăng nhập chỉ được hỗ trợ trên Windows")
}
func (p *passwordPipe) close() {}
func (p *passwordPipe) send([]byte) error {
	return errors.New("named pipe đăng nhập chỉ được hỗ trợ trên Windows")
}
