package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

// stdin is shared by all prompts; separate bufio.Readers would lose input
// that an earlier reader already buffered.
var stdin = bufio.NewReader(os.Stdin)

// keychainStore saves the secret in the login Keychain. The command is piped
// into `security -i` so the token never appears in the process list.
func keychainStore(service, secret string) error {
	u, err := user.Current()
	if err != nil {
		return err
	}

	line := fmt.Sprintf("add-generic-password -U -a %q -s %q -w %q\n", u.Username, service, secret)
	cmd := exec.Command("security", "-i")
	cmd.Stdin = strings.NewReader(line)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("security add-generic-password failed: %v: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

// keychainStoreProtected saves the secret like keychainStore, but with an
// empty trusted-application list (-T ""). macOS then guards every read of the
// secret with a prompt for the user's login password.
func keychainStoreProtected(service, account, secret string) error {
	// add-generic-password -U keeps the ACL of an existing item, so delete
	// it first to guarantee the empty trusted-application list applies.
	_ = exec.Command("security", "delete-generic-password", "-a", account, "-s", service).Run()

	line := fmt.Sprintf("add-generic-password -a %q -s %q -T \"\" -w %q\n", account, service, secret)
	cmd := exec.Command("security", "-i")
	cmd.Stdin = strings.NewReader(line)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("security add-generic-password failed: %v: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

// keychainFindAccount returns the account name stored on the Keychain item
// for the given service. Reading attributes does not touch the secret, so it
// triggers no access prompt.
func keychainFindAccount(service string) (string, error) {
	cmd := exec.Command("security", "find-generic-password", "-s", service)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("security find-generic-password failed: %v: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}

	for _, line := range strings.Split(stdout.String(), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), `"acct"<blob>=`); ok {
			return decodeKeychainBlob(value)
		}
	}
	return "", fmt.Errorf("keychain item %q has no account attribute", service)
}

// decodeKeychainBlob decodes the value of a security "<blob>" attribute.
// security renders values that contain non-printable or special characters
// (e.g. the backslash in DOMAIN\user) as a hex form followed by an escaped
// quoted form:
//
//	0x444F4D5C75736572  "DOM\134user"
//
// The hex form is the exact bytes, so prefer it; otherwise the value is a
// plain quoted ASCII string.
func decodeKeychainBlob(value string) (string, error) {
	value = strings.TrimSpace(value)
	if hexPart, ok := strings.CutPrefix(value, "0x"); ok {
		hexPart, _, _ = strings.Cut(hexPart, " ") // drop the trailing quoted form
		raw, err := hex.DecodeString(hexPart)
		if err != nil {
			return "", fmt.Errorf("decoding keychain account attribute: %w", err)
		}
		return string(raw), nil
	}
	return strings.Trim(value, `"`), nil
}

// keychainFetch reads the secret for the given service and account back from
// the login Keychain.
func keychainFetch(service, account string) (string, error) {
	cmd := exec.Command("security", "find-generic-password", "-a", account, "-s", service, "-w")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("security find-generic-password failed: %v: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}

	token := strings.TrimSpace(stdout.String())
	if token == "" {
		return "", fmt.Errorf("keychain item %q is empty", service)
	}
	return token, nil
}

// readLine prompts and reads one plain (echoed) line from stdin.
func readLine(prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// readSecret reads a line from stdin with terminal echo disabled (via stty),
// so the token is not shown on screen.
func readSecret(prompt string) (string, error) {
	fmt.Print(prompt)

	echoOff := exec.Command("stty", "-echo")
	echoOff.Stdin = os.Stdin
	echoDisabled := echoOff.Run() == nil // fails when stdin is not a TTY; read with echo then
	if echoDisabled {
		defer func() {
			echoOn := exec.Command("stty", "echo")
			echoOn.Stdin = os.Stdin
			_ = echoOn.Run()
			fmt.Println()
		}()
	}

	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
