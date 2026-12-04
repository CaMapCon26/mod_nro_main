package crypto

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAESGCMPasswordRoundTripAndFreshNonce(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	a, err := EncryptPasswordWithKey("game-password", key)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncryptPasswordWithKey("game-password", key)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("encryption must use a fresh random nonce")
	}
	got, err := DecryptPasswordWithKey(a, key)
	if err != nil || got != "game-password" {
		t.Fatalf("round trip = %q, %v", got, err)
	}
	var env PasswordEnvelope
	if err := json.Unmarshal([]byte(a), &env); err != nil {
		t.Fatal(err)
	}
	if env.Version != 2 || env.Algorithm != "AES-256-GCM" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestVaultCorruptionAndMissingKeyAreReported(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI vault test requires Windows")
	}
	dir := t.TempDir()
	v, err := OpenPasswordVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := v.Encrypt("vault-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Set(7, encrypted); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "encrypted_passwords.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenPasswordVault(dir); err == nil {
		t.Fatal("corrupt vault file was accepted")
	}
	if err := v.Set(7, encrypted); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "security", "master_key.dat")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenPasswordVault(dir); err == nil {
		t.Fatal("missing master key was silently replaced")
	}
}

func TestVaultResetJournalRecoversBeforeOrAfterDatabaseCommit(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI vault test requires Windows")
	}
	v, err := OpenPasswordVault(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	old2, _ := v.Encrypt("old-two")
	old3, _ := v.Encrypt("old-three")
	if err := v.SetMany(map[int]string{2: old2, 3: old3}); err != nil {
		t.Fatal(err)
	}
	new1, _ := v.Encrypt("old-two")
	new2, _ := v.Encrypt("old-three")
	if err := v.BeginReplace(map[int]string{1: new1, 2: new2}); err != nil {
		t.Fatal(err)
	}
	if err := v.RecoverReplace([]int{2, 3}); err != nil {
		t.Fatal(err)
	}
	if !v.Has(3) || v.Has(1) {
		t.Fatal("pre-commit reset recovery did not restore old mapping")
	}
	if err := v.BeginReplace(map[int]string{1: new1, 2: new2}); err != nil {
		t.Fatal(err)
	}
	if err := v.RecoverReplace([]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if !v.Has(1) || v.Has(3) {
		t.Fatal("post-commit reset recovery did not keep new mapping")
	}
}

func TestAESGCMRejectsTamperingWrongKeyAndMalformedNonce(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	encoded, err := EncryptPasswordWithKey("pw", key)
	if err != nil {
		t.Fatal(err)
	}
	var tamperedEnv PasswordEnvelope
	_ = json.Unmarshal([]byte(encoded), &tamperedEnv)
	sealed, _ := base64.RawStdEncoding.DecodeString(tamperedEnv.Ciphertext)
	sealed[0] ^= 1
	tamperedEnv.Ciphertext = base64.RawStdEncoding.EncodeToString(sealed)
	tamperedBytes, _ := json.Marshal(tamperedEnv)
	tampered := string(tamperedBytes)
	if _, err := DecryptPasswordWithKey(tampered, key); err == nil {
		t.Fatal("tampered envelope accepted")
	}
	if _, err := DecryptPasswordWithKey(encoded, []byte("abcdef0123456789abcdef0123456789")); err == nil {
		t.Fatal("wrong key accepted")
	}
	var env PasswordEnvelope
	_ = json.Unmarshal([]byte(encoded), &env)
	env.Nonce = "AA"
	badNonce, _ := json.Marshal(env)
	if _, err := DecryptPasswordWithKey(string(badNonce), key); err == nil {
		t.Fatal("bad nonce accepted")
	}
	_ = json.Unmarshal([]byte(encoded), &env)
	raw, _ := base64.RawStdEncoding.DecodeString(env.Ciphertext)
	raw[len(raw)-1] ^= 1
	env.Ciphertext = base64.RawStdEncoding.EncodeToString(raw)
	badTag, _ := json.Marshal(env)
	if _, err := DecryptPasswordWithKey(string(badTag), key); err == nil {
		t.Fatal("bad authentication tag accepted")
	}
}
