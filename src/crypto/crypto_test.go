// File crypto_test.go covers legacy decrypt-only migration compatibility and UTF-8 HEX.
package crypto

import "testing"

func TestLegacyTripleDESDecryptsKnownData(t *testing.T) {
	vectors := []struct {
		plain  string
		expect string
	}{
		{"123456", "yAlxXavLgpA="},
		{"test_pass_123", "KxvDcAOZojbaaCbPOIo6tQ=="},
		{"Tiếng Việt UTF-8", "NmX0cmrtjLYqZTkCYcrTfDOxsONMx9rN"},
	}

	for _, tc := range vectors {
		plain, err := DecryptLegacyPassword(tc.expect)
		if err != nil {
			t.Fatalf("DecryptLegacyPassword(%q) lỗi: %v", tc.expect, err)
		}
		if plain != tc.plain {
			t.Fatalf("giải mã vector .NET sai: got %q, want %q", plain, tc.plain)
		}
	}
}

func TestDecryptPasswordInvalidInputs(t *testing.T) {
	invalid := []string{"not-base64!!!", "", "AAAA"}
	for _, s := range invalid {
		if _, err := DecryptLegacyPassword(s); err == nil {
			t.Fatalf("kỳ vọng lỗi với đầu vào không hợp lệ %q", s)
		}
	}
}

func TestHexCodec(t *testing.T) {
	plain := "MOD X · H TEAM|ModPC|OpenSource"
	encoded := EncodeUTF8Hex(plain)
	decoded, err := DecodeUTF8Hex(encoded)
	if err != nil {
		t.Fatalf("DecodeUTF8Hex lỗi: %v", err)
	}
	if decoded != plain {
		t.Fatalf("HEX roundtrip sai: got %q, want %q", decoded, plain)
	}
	if _, err := DecodeUTF8Hex("ZZZ"); err == nil {
		t.Fatal("kỳ vọng lỗi khi giải mã chuỗi HEX hỏng")
	}
}
