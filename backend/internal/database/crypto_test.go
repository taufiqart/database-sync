package database

import (
	"testing"
)

func TestEncryptDecryptRoundtrip(t *testing.T) {
	key := "this32bytetestencryptionkey!!!!!"
	plaintext := "my-secret-password-123"

	enc, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if enc == "" {
		t.Fatal("Encrypt returned empty string")
	}
	if enc == plaintext {
		t.Fatal("Encrypt returned plaintext (no encryption)")
	}

	dec, err := Decrypt(enc, key)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != plaintext {
		t.Fatalf("Decrypt mismatch: got %q, want %q", dec, plaintext)
	}
}

func TestEncryptEmptyPlaintext(t *testing.T) {
	key := "this32bytetestencryptionkey!!!!!"
	enc, err := Encrypt("", key)
	if err != nil {
		t.Fatalf("Encrypt empty failed: %v", err)
	}
	dec, err := Decrypt(enc, key)
	if err != nil {
		t.Fatalf("Decrypt empty failed: %v", err)
	}
	if dec != "" {
		t.Fatalf("Decrypt empty mismatch: got %q", dec)
	}
}

func TestDecryptWrongKey(t *testing.T) {
	key1 := "this32bytetestencryptionkey!!!!!"
	key2 := "this32bytetestencryptionkey???-"
	plaintext := "secret-data"

	enc, err := Encrypt(plaintext, key1)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	_, err = Decrypt(enc, key2)
	if err == nil {
		t.Fatal("Decrypt with wrong key should fail")
	}
}

func TestDecryptInvalidBase64(t *testing.T) {
	key := "this32bytetestencryptionkey!!!!!"
	_, err := Decrypt("not-base64!!!", key)
	if err == nil {
		t.Fatal("Decrypt invalid base64 should fail")
	}
}

func TestDecryptShortCiphertext(t *testing.T) {
	key := "this32bytetestencryptionkey!!!!!"
	_, err := Decrypt("c29tZXRoaW5n", key)
	if err == nil {
		t.Fatal("Decrypt short ciphertext should fail")
	}
}

func TestGenerateKey(t *testing.T) {
	k1 := GenerateKey()
	k2 := GenerateKey()
	if len(k1) != 32 {
		t.Fatalf("GenerateKey length: got %d, want 32", len(k1))
	}
	if k1 == k2 {
		t.Fatal("GenerateKey should produce unique keys")
	}
}

func TestEncryptWithWrongKeySize(t *testing.T) {
	_, err := Encrypt("test", "short-key")
	if err == nil {
		t.Fatal("Encrypt with short key should fail")
	}
}
