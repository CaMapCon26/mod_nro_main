//go:build windows

package crypto

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

func loadOrCreateProtectedKey(path, vaultPath string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		if len(raw) < 5 || string(raw[:4]) != "DPK1" {
			return nil, errors.New("master_key.dat không đúng định dạng DPAPI; không tạo khóa thay thế")
		}
		in := windows.DataBlob{Size: uint32(len(raw) - 4), Data: &raw[4]}
		var out windows.DataBlob
		if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, 0, &out); err != nil {
			return nil, fmt.Errorf("DPAPI không mở được khóa hiện có: %w", err)
		}
		defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
		key := unsafe.Slice(out.Data, int(out.Size))
		if len(key) != 32 {
			return nil, errors.New("khóa master không đúng 32 byte")
		}
		return append([]byte(nil), key...), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("không đọc được master_key.dat: %w", err)
	}
	if _, err := os.Stat(vaultPath); err == nil {
		return nil, errors.New("mất master_key.dat trong khi encrypted_passwords.json còn tồn tại; không tạo khóa mới để tránh mất mật khẩu")
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("sinh khóa master thất bại: %w", err)
	}
	in := windows.DataBlob{Size: uint32(len(key)), Data: &key[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, fmt.Errorf("DPAPI không bảo vệ được khóa master: %w", err)
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	protected := append([]byte("DPK1"), unsafe.Slice(out.Data, int(out.Size))...)
	if err := writeAtomicFile(filepath.Dir(path), path, ".master-key-*.tmp", protected, 0o600); err != nil {
		return nil, fmt.Errorf("không lưu được master_key.dat: %w", err)
	}
	return key, nil
}
