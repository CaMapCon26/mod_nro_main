//go:build windows

package launcher

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
)

type passwordPipe struct {
	name   string
	handle windows.Handle
}

func newPasswordPipe() (*passwordPipe, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, err
	}
	name := "modx-login-" + hex.EncodeToString(random[:])
	path, err := windows.UTF16PtrFromString(`\\.\pipe\` + name)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.PIPE_ACCESS_OUTBOUND)
	mode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | windows.PIPE_REJECT_REMOTE_CLIENTS)
	h, err := windows.CreateNamedPipe(path, flags, mode, 1, 4096, 4096, 5000, nil)
	if err != nil {
		return nil, fmt.Errorf("không tạo được named pipe đăng nhập: %w", err)
	}
	return &passwordPipe{name: name, handle: h}, nil
}

func (p *passwordPipe) close() {
	if p != nil && p.handle != windows.InvalidHandle {
		_ = windows.CloseHandle(p.handle)
		p.handle = windows.InvalidHandle
	}
}

func (p *passwordPipe) send(secret []byte) error {
	connected := make(chan error, 1)
	go func() {
		err := windows.ConnectNamedPipe(p.handle, nil)
		if err == windows.ERROR_PIPE_CONNECTED {
			err = nil
		}
		connected <- err
	}()
	select {
	case err := <-connected:
		if err != nil {
			return fmt.Errorf("client không kết nối được named pipe: %w", err)
		}
	case <-time.After(10 * time.Second):
		p.close()
		return fmt.Errorf("client không đọc được mật khẩu qua named pipe trong 10 giây")
	}
	frameData := make([]byte, 4+len(secret))
	defer func() {
		for i := range frameData {
			frameData[i] = 0
		}
	}()
	binary.LittleEndian.PutUint32(frameData, uint32(len(secret)))
	copy(frameData[4:], secret)
	frame := frameData
	for len(frame) > 0 {
		var written uint32
		err := windows.WriteFile(p.handle, frame, &written, nil)
		if err != nil {
			return fmt.Errorf("không truyền được mật khẩu qua named pipe: %w", err)
		}
		if written == 0 {
			return fmt.Errorf("named pipe không ghi được dữ liệu mật khẩu")
		}
		frame = frame[written:]
	}
	return nil
}
