package main

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	token := "github_pat_11ABCDEF_example"

	armored, err := encryptWithPassphrase(token, "correct horse battery staple")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if !strings.Contains(armored, "-----BEGIN AGE ENCRYPTED FILE-----") || !strings.Contains(armored, armorEnd) {
		t.Fatalf("output is not ASCII-armored:\n%s", armored)
	}
	if strings.Contains(armored, token) {
		t.Fatal("armored output contains the plaintext token")
	}

	got, err := decryptWithPassphrase(armored, "correct horse battery staple")
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if got != token {
		t.Fatalf("round trip mismatch: got %q, want %q", got, token)
	}
}

func TestDecryptWrongPassphrase(t *testing.T) {
	armored, err := encryptWithPassphrase("secret", "right")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if _, err := decryptWithPassphrase(armored, "wrong"); err == nil {
		t.Fatal("decrypt with wrong passphrase succeeded")
	}
}
