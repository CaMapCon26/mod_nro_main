//go:build !windows

package crypto

import "errors"

func loadOrCreateProtectedKey(_, _ string) ([]byte, error) {
	return nil, errors.New("kho mật khẩu DPAPI chỉ được hỗ trợ trên Windows")
}
