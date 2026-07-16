package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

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

// keychainFetch reads the secret back from the login Keychain.
func keychainFetch(service string) (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}

	cmd := exec.Command("security", "find-generic-password", "-a", u.Username, "-s", service, "-w")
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

// bufReadLine reads one plain (echoed) line from stdin.
func bufReadLine() (string, error) {
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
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

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
