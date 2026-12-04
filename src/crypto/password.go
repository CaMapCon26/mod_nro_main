package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

const PasswordFormatVersion = 2
const maxGamePasswordBytes = 4096

type PasswordEnvelope struct {
	Version    int    `json:"version"`
	Algorithm  string `json:"algorithm"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

func EncryptPasswordWithKey(plain string, key []byte) (string, error) {
	return EncryptPasswordBytesWithKey([]byte(plain), key)
}

func EncryptPasswordBytesWithKey(plain, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("khóa AES-256 phải dài đúng 32 byte")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("khóa AES không hợp lệ: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("khởi tạo AES-GCM thất bại: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("tạo nonce thất bại: %w", err)
	}
	sealed := aead.Seal(nil, nonce, plain, []byte("modx-password-v2"))
	env := PasswordEnvelope{Version: PasswordFormatVersion, Algorithm: "AES-256-GCM", Nonce: base64.RawStdEncoding.EncodeToString(nonce), Ciphertext: base64.RawStdEncoding.EncodeToString(sealed)}
	raw, err := json.Marshal(env)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func DecryptPasswordWithKey(encoded string, key []byte) (string, error) {
	plain, err := DecryptPasswordBytesWithKey(encoded, key)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func DecryptPasswordBytesWithKey(encoded string, key []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, errors.New("khóa AES-256 phải dài đúng 32 byte")
	}
	var env PasswordEnvelope
	if err := json.Unmarshal([]byte(encoded), &env); err != nil {
		return nil, errors.New("mật khẩu mã hóa không đúng định dạng v2")
	}
	if env.Version != PasswordFormatVersion || env.Algorithm != "AES-256-GCM" {
		return nil, errors.New("phiên bản hoặc thuật toán mật khẩu không được hỗ trợ")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("khóa AES không hợp lệ: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce, err := base64.RawStdEncoding.DecodeString(env.Nonce)
	if err != nil || len(nonce) != aead.NonceSize() {
		return nil, errors.New("nonce AES-GCM không hợp lệ")
	}
	sealed, err := base64.RawStdEncoding.DecodeString(env.Ciphertext)
	if err != nil || len(sealed) < aead.Overhead() {
		return nil, errors.New("ciphertext hoặc authentication tag không hợp lệ")
	}
	plain, err := aead.Open(nil, nonce, sealed, []byte("modx-password-v2"))
	if err != nil {
		return nil, errors.New("không xác thực/giải mã được mật khẩu; dữ liệu có thể đã bị sửa hoặc khóa không khớp")
	}
	return plain, nil
}

type passwordFile struct {
	Version  int               `json:"version"`
	Accounts map[string]string `json:"accounts"`
}

// PasswordVault stores account ciphertexts separately from the SQLite account records.
type PasswordVault struct {
	mu        sync.Mutex
	dir, file string
	key       []byte
	data      passwordFile
	closed    bool
}

func (v *PasswordVault) Close() {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.key {
		v.key[i] = 0
	}
	v.key = nil
	v.closed = true
}

func OpenPasswordVault(dataDir string) (*PasswordVault, error) {
	if err := os.MkdirAll(filepath.Join(dataDir, "security"), 0o700); err != nil {
		return nil, fmt.Errorf("không tạo được thư mục khóa: %w", err)
	}
	keyPath := filepath.Join(dataDir, "security", "master_key.dat")
	vaultPath := filepath.Join(dataDir, "encrypted_passwords.json")
	key, err := loadOrCreateProtectedKey(keyPath, vaultPath)
	if err != nil {
		return nil, err
	}
	v := &PasswordVault{dir: dataDir, file: vaultPath, key: key, data: passwordFile{Version: 1, Accounts: map[string]string{}}}
	raw, err := os.ReadFile(vaultPath)
	if err == nil {
		if err := json.Unmarshal(raw, &v.data); err != nil || v.data.Version != 1 || v.data.Accounts == nil {
			return nil, errors.New("encrypted_passwords.json bị hỏng hoặc không đúng phiên bản; dữ liệu chưa bị ghi đè")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("không đọc được kho mật khẩu: %w", err)
	}
	for id, value := range v.data.Accounts {
		if err := validatePasswordCipher(value, key); err != nil {
			return nil, fmt.Errorf("mật khẩu của tài khoản %s không hợp lệ: %w", id, err)
		}
	}
	return v, nil
}

func (v *PasswordVault) Encrypt(plain string) (string, error) {
	if len(plain) > maxGamePasswordBytes {
		return "", errors.New("mật khẩu vượt quá giới hạn 4096 byte của kênh đăng nhập")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return "", errors.New("kho mật khẩu đã đóng")
	}
	return EncryptPasswordWithKey(plain, v.key)
}
func (v *PasswordVault) EncryptBytes(plain []byte) (string, error) {
	if len(plain) > maxGamePasswordBytes {
		return "", errors.New("mật khẩu vượt quá giới hạn 4096 byte của kênh đăng nhập")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return "", errors.New("kho mật khẩu đã đóng")
	}
	return EncryptPasswordBytesWithKey(plain, v.key)
}
func (v *PasswordVault) DecryptBytes(encoded string) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil, errors.New("kho mật khẩu đã đóng")
	}
	return DecryptPasswordBytesWithKey(encoded, v.key)
}

func (v *PasswordVault) GetBytes(accountID int) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil, errors.New("kho mật khẩu đã đóng")
	}
	encoded, ok := v.data.Accounts[strconv.Itoa(accountID)]
	if !ok {
		return nil, fmt.Errorf("không tìm thấy mật khẩu mã hóa cho tài khoản #%d", accountID)
	}
	return DecryptPasswordBytesWithKey(encoded, v.key)
}
func (v *PasswordVault) Export(accountID int) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return "", errors.New("kho mật khẩu đã đóng")
	}
	if v.closed {
		return "", errors.New("kho mật khẩu đã đóng")
	}
	encoded, ok := v.data.Accounts[strconv.Itoa(accountID)]
	if !ok {
		return "", fmt.Errorf("không tìm thấy mật khẩu mã hóa cho tài khoản #%d", accountID)
	}
	return encoded, nil
}
func (v *PasswordVault) Has(accountID int) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	_, ok := v.data.Accounts[strconv.Itoa(accountID)]
	return ok
}
func (v *PasswordVault) ValidateImport(encoded string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	return validatePasswordCipher(encoded, v.key)
}

func validatePasswordCipher(encoded string, key []byte) error {
	plain, err := DecryptPasswordBytesWithKey(encoded, key)
	if err == nil && len(plain) > maxGamePasswordBytes {
		err = errors.New("mật khẩu vượt quá giới hạn 4096 byte của kênh đăng nhập")
	}
	for i := range plain {
		plain[i] = 0
	}
	return err
}
func (v *PasswordVault) Set(accountID int, encoded string) error {
	if accountID <= 0 {
		return errors.New("ID tài khoản không hợp lệ")
	}
	if err := v.ValidateImport(encoded); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	next := passwordFile{Version: 1, Accounts: make(map[string]string, len(v.data.Accounts)+1)}
	for k, val := range v.data.Accounts {
		next.Accounts[k] = val
	}
	next.Accounts[strconv.Itoa(accountID)] = encoded
	if err := v.write(next); err != nil {
		return err
	}
	v.data = next
	return nil
}
func (v *PasswordVault) SetMany(values map[int]string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	next := passwordFile{Version: 1, Accounts: make(map[string]string, len(v.data.Accounts)+len(values))}
	for k, val := range v.data.Accounts {
		next.Accounts[k] = val
	}
	for id, val := range values {
		if id <= 0 {
			return errors.New("ID tài khoản không hợp lệ")
		}
		if err := validatePasswordCipher(val, v.key); err != nil {
			return err
		}
		next.Accounts[strconv.Itoa(id)] = val
	}
	if err := v.write(next); err != nil {
		return err
	}
	v.data = next
	return nil
}
func (v *PasswordVault) Delete(ids []int) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	next := passwordFile{Version: 1, Accounts: make(map[string]string, len(v.data.Accounts))}
	for k, val := range v.data.Accounts {
		next.Accounts[k] = val
	}
	for _, id := range ids {
		delete(next.Accounts, strconv.Itoa(id))
	}
	if err := v.write(next); err != nil {
		return err
	}
	v.data = next
	return nil
}
func (v *PasswordVault) Replace(values map[int]string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	next := passwordFile{Version: 1, Accounts: make(map[string]string, len(values))}
	for id, val := range values {
		if id <= 0 {
			return errors.New("ID tài khoản không hợp lệ")
		}
		if err := validatePasswordCipher(val, v.key); err != nil {
			return err
		}
		next.Accounts[strconv.Itoa(id)] = val
	}
	if err := v.write(next); err != nil {
		return err
	}
	v.data = next
	return nil
}

// BeginReplace journals the prior vault before changing account-ID mappings.
func (v *PasswordVault) BeginReplace(values map[int]string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	backupPath := v.file + ".reset-backup"
	if _, err := os.Stat(backupPath); err == nil {
		return errors.New("đã có giao dịch sắp xếp ID cần phục hồi")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	backup, err := json.MarshalIndent(v.data, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomicFile(v.dir, backupPath, ".password-vault-backup-*.tmp", backup, 0o600); err != nil {
		return fmt.Errorf("không sao lưu vault trước khi đổi ID: %w", err)
	}
	next, err := v.buildData(values)
	if err != nil {
		_ = os.Remove(backupPath)
		return err
	}
	if err := v.write(next); err != nil {
		_ = os.Remove(backupPath)
		return err
	}
	v.data = next
	return nil
}

// FinishReplace commits or rolls back the pending vault ID remap.
func (v *PasswordVault) FinishReplace(commit bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	backupPath := v.file + ".reset-backup"
	if !commit {
		raw, err := os.ReadFile(backupPath)
		if err != nil {
			return err
		}
		var prior passwordFile
		if err := json.Unmarshal(raw, &prior); err != nil || prior.Version != 1 || prior.Accounts == nil {
			return errors.New("bản sao lưu vault cho đổi ID bị hỏng")
		}
		for _, value := range prior.Accounts {
			if err := validatePasswordCipher(value, v.key); err != nil {
				return err
			}
		}
		if err := v.write(prior); err != nil {
			return err
		}
		v.data = prior
	}
	if err := os.Remove(backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// RecoverReplace resolves a crash by comparing SQLite IDs with the current and journaled vault maps.
func (v *PasswordVault) RecoverReplace(accountIDs []int) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("kho mật khẩu đã đóng")
	}
	backupPath := v.file + ".reset-backup"
	raw, err := os.ReadFile(backupPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var prior passwordFile
	if err := json.Unmarshal(raw, &prior); err != nil || prior.Version != 1 || prior.Accounts == nil {
		return errors.New("bản sao lưu vault cho đổi ID bị hỏng; dữ liệu được giữ nguyên")
	}
	for _, value := range prior.Accounts {
		if err := validatePasswordCipher(value, v.key); err != nil {
			return fmt.Errorf("bản sao lưu vault không hợp lệ: %w", err)
		}
	}
	currentFits, priorFits := true, true
	for _, id := range accountIDs {
		key := strconv.Itoa(id)
		if _, ok := v.data.Accounts[key]; !ok {
			currentFits = false
		}
		if _, ok := prior.Accounts[key]; !ok {
			priorFits = false
		}
	}
	if currentFits {
		return os.Remove(backupPath)
	}
	if priorFits {
		if err := v.write(prior); err != nil {
			return err
		}
		v.data = prior
		return os.Remove(backupPath)
	}
	return errors.New("không thể xác định mapping mật khẩu sau khi dừng đột ngột; giữ nguyên cả hai file vault")
}

func (v *PasswordVault) buildData(values map[int]string) (passwordFile, error) {
	next := passwordFile{Version: 1, Accounts: make(map[string]string, len(values))}
	for id, val := range values {
		if id <= 0 {
			return passwordFile{}, errors.New("ID tài khoản không hợp lệ")
		}
		if err := validatePasswordCipher(val, v.key); err != nil {
			return passwordFile{}, err
		}
		next.Accounts[strconv.Itoa(id)] = val
	}
	return next, nil
}
func (v *PasswordVault) write(data passwordFile) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomicFile(v.dir, v.file, ".encrypted-passwords-*.tmp", raw, 0o600)
}

func writeAtomicFile(dir, path, pattern string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return fmt.Errorf("atomic rename failed: %w", err)
	}
	return nil
}
