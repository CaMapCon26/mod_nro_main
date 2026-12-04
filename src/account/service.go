// File service.go điều phối nghiệp vụ tài khoản giữa giao diện và lớp storage/crypto.
// Hàm chính: ListForDisplay, AddOne, ImportBulk, ChangePassword, ChangeNote, ChangeProxy, ClearProxy, Delete, DeleteAll, ResetIDs.
package account

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"modx/hteam-modpc/src/crypto"
	"modx/hteam-modpc/src/storage"
)

// DisplayAccount là dữ liệu tài khoản đã áp dụng tùy chọn ẩn tài khoản/proxy để hiện lên bảng.
type DisplayAccount struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Server   int    `json:"server"`
	Proxy    string `json:"proxy"`
	Note     string `json:"note"`
}

// AddOneInput chứa dữ liệu thêm 1 tài khoản từ hộp thoại UI.
type AddOneInput struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	PasswordMode string `json:"passwordMode"`
	Server       int    `json:"server"`
	Note         string `json:"note"`
	Proxy        string `json:"proxy"`
}

// ImportBulkInput chứa dữ liệu nhập nhiều tài khoản từ hộp thoại UI.
type ImportBulkInput struct {
	RawText          string       `json:"rawText"`
	Format           ImportFormat `json:"format"`
	AlreadyEncrypted bool         `json:"alreadyEncrypted"`
}

// Service cung cấp các thao tác quản lý tài khoản sạch và an toàn.
type Service struct {
	store *storage.Store
	vault *crypto.PasswordVault
}

// NewSecureService opens the DPAPI-backed vault and migrates existing 3DES account records.
func NewSecureService(store *storage.Store, dataDir string) (*Service, error) {
	accounts, err := store.ListAccounts()
	if err != nil {
		return nil, err
	}
	_, keyErr := os.Stat(filepath.Join(dataDir, "security", "master_key.dat"))
	_, vaultErr := os.Stat(filepath.Join(dataDir, "encrypted_passwords.json"))
	if errors.Is(keyErr, os.ErrNotExist) && errors.Is(vaultErr, os.ErrNotExist) {
		for _, acc := range accounts {
			if acc.Password == "vault:v2" {
				return nil, errors.New("mất master_key.dat và encrypted_passwords.json trong khi tài khoản vẫn tham chiếu vault; không tạo khóa mới")
			}
		}
	}
	vault, err := crypto.OpenPasswordVault(dataDir)
	if err != nil {
		return nil, err
	}
	s := &Service{store: store, vault: vault}
	if err := vault.RecoverReplace(accountIDs(accounts)); err != nil {
		vault.Close()
		return nil, err
	}
	if err := s.migrateLegacyPasswords(dataDir); err != nil {
		vault.Close()
		return nil, err
	}
	return s, nil
}

func (s *Service) migrateLegacyPasswords(dataDir string) error {
	accounts, err := s.store.ListAccounts()
	if err != nil {
		return err
	}
	var legacy []storage.Account
	var alreadyMigrated []int
	for _, acc := range accounts {
		if acc.Password == "vault:v2" {
			if !s.vault.Has(acc.ID) {
				return fmt.Errorf("tài khoản #%d thiếu bản ghi trong encrypted_passwords.json; giữ nguyên dữ liệu để khôi phục", acc.ID)
			}
			continue
		}
		if s.vault.Has(acc.ID) {
			alreadyMigrated = append(alreadyMigrated, acc.ID)
			continue
		}
		legacy = append(legacy, acc)
	}
	if len(legacy) == 0 {
		if len(alreadyMigrated) > 0 {
			return s.store.MarkPasswordsInVault(alreadyMigrated)
		}
		return nil
	}
	backup := filepath.Join(dataDir, "app.data.pre-aes.bak")
	if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
		if err := s.store.Backup(backup); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	encoded := make(map[int]string, len(legacy))
	for _, acc := range legacy {
		plain, err := crypto.DecryptLegacyPasswordBytes(acc.Password)
		if err != nil {
			return fmt.Errorf("không giải mã được mật khẩu 3DES của tài khoản #%d; bản gốc được giữ nguyên: %w", acc.ID, err)
		}
		ciphertext, err := s.vault.EncryptBytes(plain)
		for i := range plain {
			plain[i] = 0
		}
		if err != nil {
			return fmt.Errorf("mã hóa lại mật khẩu #%d thất bại: %w", acc.ID, err)
		}
		if err := s.vault.ValidateImport(ciphertext); err != nil {
			return fmt.Errorf("xác minh mật khẩu #%d thất bại: %w", acc.ID, err)
		}
		encoded[acc.ID] = ciphertext
	}
	if err := s.vault.SetMany(encoded); err != nil {
		return fmt.Errorf("không lưu được mật khẩu đã migration: %w", err)
	}
	ids := make([]int, 0, len(encoded))
	for id := range encoded {
		ids = append(ids, id)
	}
	if err := s.store.MarkPasswordsInVault(ids); err != nil {
		return fmt.Errorf("vault đã được lưu nhưng chưa thể cập nhật SQLite; dữ liệu cũ vẫn còn: %w", err)
	}
	if len(alreadyMigrated) > 0 {
		if err := s.store.MarkPasswordsInVault(alreadyMigrated); err != nil {
			return err
		}
	}
	return nil
}

// ListForDisplay lấy danh sách tài khoản và tự che bằng dấu '*' nếu người dùng bật ẩn.
func (s *Service) ListForDisplay(hideUser, hideProxy bool) ([]DisplayAccount, error) {
	accounts, err := s.store.ListAccounts()
	if err != nil {
		return nil, err
	}

	out := make([]DisplayAccount, 0, len(accounts))
	for _, acc := range accounts {
		out = append(out, DisplayAccount{
			ID:       acc.ID,
			Username: maskIf(acc.Username, hideUser),
			Server:   acc.Server,
			Proxy:    maskIf(acc.Proxy, hideProxy),
			Note:     acc.Note,
		})
	}
	return out, nil
}

// AddOne validates and stores the password in the separate AES-GCM vault.
func (s *Service) AddOne(in AddOneInput) (storage.Account, error) {
	username := strings.TrimSpace(in.Username)
	password := in.Password
	if username == "" || password == "" {
		return storage.Account{}, errors.New("tài khoản và mật khẩu không được để trống")
	}
	if strings.Contains(username, "|") || strings.Contains(password, "|") {
		return storage.Account{}, errors.New("tài khoản và mật khẩu không được chứa ký tự '|'")
	}
	if in.Server <= 0 {
		return storage.Account{}, errors.New("máy chủ phải lớn hơn 0")
	}
	proxy := strings.TrimSpace(in.Proxy)
	if proxy != "" {
		if err := ValidateProxyLine(proxy); err != nil {
			return storage.Account{}, err
		}
		proxy = NormalizeProxyLine(proxy)
	}
	if s.vault == nil {
		return storage.Account{}, errors.New("dịch vụ mật khẩu an toàn chưa được khởi tạo")
	}

	stored := "vault:v2"
	var encrypted string
	if in.PasswordMode == "encrypted" {
		encrypted = strings.TrimSpace(password)
		if err := s.vault.ValidateImport(encrypted); err != nil {
			return storage.Account{}, fmt.Errorf("encrypted password không hợp lệ: %w", err)
		}
		plain, err := s.vault.DecryptBytes(encrypted)
		if err != nil {
			return storage.Account{}, err
		}
		defer func() {
			for i := range plain {
				plain[i] = 0
			}
		}()
		if bytes.Contains(plain, []byte("|")) {
			return storage.Account{}, errors.New("mật khẩu không được chứa ký tự '|' theo định dạng đăng nhập game")
		}
	} else {
		var err error
		encrypted, err = s.vault.Encrypt(strings.TrimSpace(password))
		if err != nil {
			return storage.Account{}, err
		}
	}
	acc, err := s.store.InsertAccount(storage.Account{
		Username: username,
		Password: stored,
		Server:   in.Server,
		Note:     strings.TrimSpace(in.Note),
		Proxy:    proxy,
	})
	if err != nil {
		return storage.Account{}, err
	}
	if s.vault != nil {
		if err := s.vault.Set(acc.ID, encrypted); err != nil {
			_ = s.store.DeleteAccounts([]int{acc.ID})
			return storage.Account{}, fmt.Errorf("không lưu được mật khẩu an toàn: %w", err)
		}
	}
	return acc, nil
}

// ImportBulk parses account rows and stores validated AES-GCM ciphertexts in the vault.
func (s *Service) ImportBulk(in ImportBulkInput) (int, error) {
	parsed, err := ParseBulkAccounts(in.RawText, in.Format)
	if err != nil {
		return 0, err
	}

	toInsert := make([]storage.Account, 0, len(parsed))
	if s.vault == nil {
		return 0, errors.New("dịch vụ mật khẩu an toàn chưa được khởi tạo")
	}
	for idx, item := range parsed {
		if strings.Contains(item.Username, "|") {
			return 0, fmt.Errorf("dòng %d (%s): tài khoản không được chứa ký tự '|'", idx+1, item.Username)
		}
		proxy := strings.TrimSpace(item.Proxy)
		if proxy != "" {
			if err := ValidateProxyLine(proxy); err != nil {
				return 0, fmt.Errorf("dòng %d (%s): %w", idx+1, item.Username, err)
			}
			proxy = NormalizeProxyLine(proxy)
		}
		storedPass := item.Password
		if s.vault != nil {
			if in.AlreadyEncrypted {
				if err := s.vault.ValidateImport(storedPass); err != nil {
					return 0, fmt.Errorf("dòng %d: encrypted password không hợp lệ: %w", idx+1, err)
				}
				plain, err := s.vault.DecryptBytes(storedPass)
				if err != nil {
					return 0, err
				}
				if bytes.Contains(plain, []byte("|")) {
					for i := range plain {
						plain[i] = 0
					}
					return 0, fmt.Errorf("dòng %d: mật khẩu giải mã không được chứa ký tự '|'", idx+1)
				}
				for i := range plain {
					plain[i] = 0
				}
			} else {
				if strings.Contains(item.Password, "|") {
					return 0, fmt.Errorf("dòng %d: mật khẩu không được chứa ký tự '|'", idx+1)
				}
				storedPass, err = s.vault.Encrypt(item.Password)
				if err != nil {
					return 0, err
				}
			}
		}
		if s.vault != nil {
			toInsert = append(toInsert, storage.Account{Username: item.Username, Password: "vault:v2", Server: item.Server, Note: item.Note, Proxy: proxy})
			continue
		}
		toInsert = append(toInsert, storage.Account{
			Username: item.Username,
			Password: storedPass,
			Server:   item.Server,
			Note:     item.Note,
			Proxy:    proxy,
		})
	}

	inserted, err := s.store.InsertAccountsBatch(toInsert)
	if err != nil {
		return 0, err
	}
	if s.vault != nil {
		vaultValues := make(map[int]string, len(inserted))
		for i, acc := range inserted {
			item := parsed[i]
			value := item.Password
			if !in.AlreadyEncrypted {
				value, err = s.vault.Encrypt(item.Password)
				if err != nil {
					_ = s.store.DeleteAccounts(accountIDs(inserted))
					return 0, err
				}
			}
			vaultValues[acc.ID] = value
		}
		if err := s.vault.SetMany(vaultValues); err != nil {
			_ = s.store.DeleteAccounts(accountIDs(inserted))
			return 0, err
		}
	}
	return len(inserted), nil
}

// ChangePassword đổi mật khẩu hàng loạt cho các ID đã chọn.
func (s *Service) ChangePassword(ids []int, newPass string, alreadyEncrypted bool) error {
	if len(ids) == 0 {
		return errors.New("chưa chọn tài khoản nào")
	}
	if strings.TrimSpace(newPass) == "" {
		return errors.New("mật khẩu mới không được để trống")
	}
	if s.vault == nil {
		return errors.New("dịch vụ mật khẩu an toàn chưa được khởi tạo")
	}
	stored := newPass
	if alreadyEncrypted {
		stored = strings.TrimSpace(newPass)
		if err := s.vault.ValidateImport(stored); err != nil {
			return fmt.Errorf("encrypted password không hợp lệ: %w", err)
		}
		plain, err := s.vault.DecryptBytes(stored)
		if err != nil {
			return err
		}
		if bytes.Contains(plain, []byte("|")) {
			for i := range plain {
				plain[i] = 0
			}
			return errors.New("mật khẩu không được chứa ký tự '|' theo định dạng đăng nhập game")
		}
		for i := range plain {
			plain[i] = 0
		}
	} else {
		if strings.Contains(newPass, "|") {
			return errors.New("mật khẩu mới không được chứa ký tự '|'")
		}
		var err error
		stored, err = s.vault.Encrypt(newPass)
		if err != nil {
			return err
		}
	}
	values := make(map[int]string, len(ids))
	for _, id := range ids {
		values[id] = stored
	}
	if err := s.vault.SetMany(values); err != nil {
		return err
	}
	return s.store.MarkPasswordsInVault(ids)
}

func accountIDs(accounts []storage.Account) []int {
	ids := make([]int, 0, len(accounts))
	for _, a := range accounts {
		ids = append(ids, a.ID)
	}
	return ids
}

func (s *Service) PasswordBytes(accountID int) ([]byte, error) {
	if s.vault == nil {
		return nil, errors.New("vault AES-GCM chưa được bật")
	}
	return s.vault.GetBytes(accountID)
}

func (s *Service) ExportEncryptedPassword(id int) (string, error) {
	if s.vault == nil {
		return "", errors.New("vault AES-GCM chưa được bật")
	}
	return s.vault.Export(id)
}

func (s *Service) Close() {
	if s != nil && s.vault != nil {
		s.vault.Close()
	}
}

// ChangeNote đổi ghi chú hàng loạt cho các ID đã chọn.
func (s *Service) ChangeNote(ids []int, note string) error {
	if len(ids) == 0 {
		return errors.New("chưa chọn tài khoản nào")
	}
	return s.store.UpdateNoteBatch(ids, strings.TrimSpace(note))
}

// ChangeProxy kiểm tra và gán proxy xoay vòng cho các ID đã chọn.
func (s *Service) ChangeProxy(ids []int, rawProxyText string) error {
	if len(ids) == 0 {
		return errors.New("chưa chọn tài khoản nào")
	}
	proxies, err := ParseProxyLines(rawProxyText)
	if err != nil {
		return err
	}
	return s.store.UpdateProxyBatch(ids, proxies)
}

// ClearProxy xóa proxy của các ID đã chọn.
func (s *Service) ClearProxy(ids []int) error {
	if len(ids) == 0 {
		return errors.New("chưa chọn tài khoản nào")
	}
	return s.store.ClearProxyBatch(ids)
}

// Delete xóa các tài khoản theo danh sách ID.
func (s *Service) Delete(ids []int) error {
	if len(ids) == 0 {
		return errors.New("chưa chọn tài khoản nào")
	}
	if err := s.store.DeleteAccounts(ids); err != nil {
		return err
	}
	if s.vault != nil {
		return s.vault.Delete(ids)
	}
	return nil
}

// DeleteAll xóa toàn bộ tài khoản.
func (s *Service) DeleteAll() error {
	if err := s.store.DeleteAllAccounts(); err != nil {
		return err
	}
	if s.vault != nil {
		return s.vault.Replace(map[int]string{})
	}
	return nil
}

// ResetIDs đánh lại số thứ tự ID liền mạch 1..N.
func (s *Service) ResetIDs() error {
	if s.vault == nil {
		return s.store.ResetAccountIDs()
	}
	accounts, err := s.store.ListAccounts()
	if err != nil {
		return err
	}
	values := make(map[int]string, len(accounts))
	for i, acc := range accounts {
		value, err := s.vault.Export(acc.ID)
		if err != nil {
			return err
		}
		values[i+1] = value
	}
	if err := s.vault.BeginReplace(values); err != nil {
		return err
	}
	if err := s.store.ResetAccountIDs(); err != nil {
		if rollbackErr := s.vault.FinishReplace(false); rollbackErr != nil {
			return fmt.Errorf("reset thất bại: %v; rollback vault thất bại: %w", err, rollbackErr)
		}
		return err
	}
	if err := s.vault.FinishReplace(true); err != nil {
		return fmt.Errorf("đã reset ID nhưng chưa dọn được journal vault; ứng dụng sẽ tự phục hồi lần mở tới: %w", err)
	}
	return nil
}

func maskIf(val string, hide bool) string {
	if !hide || val == "" {
		return val
	}
	return strings.Repeat("*", len([]rune(val)))
}
