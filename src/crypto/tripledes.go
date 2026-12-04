// Package crypto cung cấp các thuật toán mã hóa/giải mã cho CSDL Data\app.data và giao thức Socket TCP.
// File tripledes.go triển khai 3DES-ECB + PKCS7 với khóa MD5("abcz") chuẩn cho cột Users.password.
// Chỉ dùng để migration dữ liệu cũ. Không dùng cho dữ liệu mới.
package crypto

import (
	"crypto/des"
	"crypto/md5"
	"encoding/base64"
	"errors"
	"fmt"
)

// defaultKeySeed là chuỗi khóa dùng cho CSDL app.data.
const defaultKeySeed = "abcz"

// deriveTripleDESKey tạo khóa 24 byte (K1||K2||K1) từ băm MD5 16 byte.
func deriveTripleDESKey(seed string) []byte {
	sum := md5.Sum([]byte(seed))
	key := make([]byte, 24)
	copy(key[0:16], sum[:])
	copy(key[16:24], sum[0:8])
	return key
}

// DecryptLegacyPassword reads existing 3DES-ECB records during migration.
func DecryptLegacyPassword(cipherBase64 string) (string, error) {
	plain, err := DecryptLegacyPasswordBytes(cipherBase64)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func DecryptLegacyPasswordBytes(cipherBase64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(cipherBase64)
	if err != nil {
		return nil, fmt.Errorf("chuỗi Base64 mật khẩu không hợp lệ: %w", err)
	}

	block, err := des.NewTripleDESCipher(deriveTripleDESKey(defaultKeySeed))
	if err != nil {
		return nil, fmt.Errorf("khởi tạo 3DES thất bại: %w", err)
	}

	bs := block.BlockSize()
	if len(raw) == 0 || len(raw)%bs != 0 {
		return nil, errors.New("độ dài dữ liệu mã hóa 3DES không hợp lệ")
	}

	decrypted := make([]byte, len(raw))
	for offset := 0; offset < len(raw); offset += bs {
		block.Decrypt(decrypted[offset:offset+bs], raw[offset:offset+bs])
	}

	unpadded, err := pkcs7Unpad(decrypted, bs)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), unpadded...), nil
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("dữ liệu PKCS7 không hợp lệ")
	}
	padLen := int(data[len(data)-1])
	if padLen < 1 || padLen > blockSize || padLen > len(data) {
		return nil, errors.New("giá trị padding PKCS7 không hợp lệ")
	}
	for i := len(data) - padLen; i < len(data); i++ {
		if int(data[i]) != padLen {
			return nil, errors.New("padding PKCS7 bị sai lệch")
		}
	}
	return data[:len(data)-padLen], nil
}
