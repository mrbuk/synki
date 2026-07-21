package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
	"filippo.io/age/armor"
)

const armorEnd = "-----END AGE ENCRYPTED FILE-----"

// encryptWithPassphrase encrypts the plaintext with an age scrypt recipient
// and returns it ASCII-armored, safe to share via a public channel.
func encryptWithPassphrase(plaintext, passphrase string) (string, error) {
	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	aw := armor.NewWriter(&buf)
	w, err := age.Encrypt(aw, recipient)
	if err != nil {
		return "", err
	}
	if _, err := io.WriteString(w, plaintext); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	if err := aw.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// decryptWithPassphrase reverses encryptWithPassphrase.
func decryptWithPassphrase(armored, passphrase string) (string, error) {
	identity, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return "", err
	}

	r, err := age.Decrypt(armor.NewReader(strings.NewReader(armored)), identity)
	if err != nil {
		return "", fmt.Errorf("decryption failed (wrong passphrase or corrupted block): %w", err)
	}
	plaintext, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("decryption failed (wrong passphrase or corrupted block): %w", err)
	}
	return string(plaintext), nil
}
