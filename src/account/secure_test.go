package account

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"modx/hteam-modpc/src/storage"
)

func TestSecureServiceMigratesLegacyAndAcceptsBothModes(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI-backed integration test requires Windows")
	}
	dataDir := filepath.Join(t.TempDir(), "Data")
	store, err := storage.Open(filepath.Join(dataDir, "app.data"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	legacy := "KaOMQvZ8BfTikAgC9J4RZ9fqmBAOq65s" // legacy 3DES fixture for migration only
	old, err := store.InsertAccount(storage.Account{Username: "legacy", Password: legacy, Server: 1})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := NewSecureService(store, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := store.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Password != "vault:v2" {
		t.Fatalf("inline DB password not cleared: %q", accounts[0].Password)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "app.data.pre-aes.bak")); err != nil {
		t.Fatal("migration backup missing", err)
	}
	launchPassword, err := svc.PasswordBytes(accounts[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(launchPassword) != "legacy-game-password" {
		t.Fatal("legacy migration produced wrong password")
	}
	for i := range launchPassword {
		launchPassword[i] = 0
	}
	plainAdded, err := svc.AddOne(AddOneInput{Username: "plain", Password: "plain-secret", Server: 1})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := svc.ExportEncryptedPassword(plainAdded.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(exported, "plain-secret") {
		t.Fatal("export leaked plaintext")
	}
	encAdded, err := svc.AddOne(AddOneInput{Username: "encrypted", Password: exported, PasswordMode: "encrypted", Server: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddOne(AddOneInput{Username: "bad", Password: "YWJjZA==", PasswordMode: "encrypted", Server: 1}); err == nil {
		t.Fatal("legacy Base64 was accepted as encrypted password")
	}
	for _, path := range []string{filepath.Join(dataDir, "encrypted_passwords.json"), filepath.Join(dataDir, "app.data")} {
		b, err := os.ReadFile(path)
		if err == nil && (strings.Contains(string(b), "plain-secret") || strings.Contains(string(b), "legacy-game-password")) {
			t.Fatalf("plaintext persisted in %s", path)
		}
	}
	if encAdded.ID == old.ID {
		t.Fatal("new account ID unexpectedly reused")
	}
}

func TestFailedLegacyMigrationKeepsOriginalPassword(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI-backed integration test requires Windows")
	}
	dataDir := filepath.Join(t.TempDir(), "Data")
	store, err := storage.Open(filepath.Join(dataDir, "app.data"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.InsertAccount(storage.Account{Username: "broken", Password: "not-a-valid-3des-cipher", Server: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSecureService(store, dataDir); err == nil {
		t.Fatal("invalid legacy password unexpectedly migrated")
	}
	accounts, err := store.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].Password != "not-a-valid-3des-cipher" {
		t.Fatal("migration failure changed the original account row")
	}
}
