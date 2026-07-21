package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

// runClientAddSecret prompts for the encrypted token block created on the
// host laptop, decrypts it with the passphrase, and stores the decrypted
// token in the macOS Keychain via the security command.
func runClientAddSecret() error {
	if _, err := ensureGH(); err != nil {
		return err
	}

	encrypted, err := readArmoredBlock("Paste the encrypted token block from the host laptop:")
	if err != nil {
		return err
	}

	passphrase, err := readSecret("Passphrase chosen on the host laptop: ")
	if err != nil {
		return err
	}
	token, err := decryptWithPassphrase(encrypted, passphrase)
	if err != nil {
		return err
	}

	if err := keychainStore(keychainService, token); err != nil {
		return err
	}
	fmt.Printf("Token decrypted and stored in the macOS Keychain (service %q).\n", keychainService)
	fmt.Println("Next: synki client login")
	return nil
}

// readArmoredBlock reads a multi-line age armor block from stdin, ending at
// the armor END line.
func readArmoredBlock(prompt string) (string, error) {
	fmt.Println(prompt)
	var block strings.Builder
	for {
		line, err := stdin.ReadString('\n')
		trimmed := strings.TrimSpace(line)
		if trimmed != "" || block.Len() > 0 {
			block.WriteString(trimmed)
			block.WriteString("\n")
		}
		if trimmed == armorEnd {
			return block.String(), nil
		}
		if err != nil {
			return "", fmt.Errorf("incomplete encrypted block (expected it to end with %q)", armorEnd)
		}
	}
}

// runClientLogin fetches the token from the Keychain via the security command
// and logs the gh CLI in with it.
func runClientLogin() error {
	gh, err := ensureGH()
	if err != nil {
		return err
	}

	u, err := user.Current()
	if err != nil {
		return err
	}
	token, err := keychainFetch(keychainService, u.Username)
	if err != nil {
		return fmt.Errorf("fetching token from Keychain: %w (run 'synki client add-secret' first)", err)
	}

	fmt.Println("Logging in to GitHub with the token from the Keychain ...")
	login := exec.Command(gh, "auth", "login", "--hostname", githubHost, "--git-protocol", "https", "--with-token")
	login.Env = ghEnv()
	login.Stdin = strings.NewReader(token)
	login.Stdout = os.Stdout
	login.Stderr = os.Stderr
	if err := login.Run(); err != nil {
		return fmt.Errorf("gh auth login failed: %w", err)
	}

	// Make plain git use gh as credential helper for github.com.
	setup := exec.Command(gh, "auth", "setup-git", "--hostname", githubHost)
	setup.Env = ghEnv()
	setup.Stdout = os.Stdout
	setup.Stderr = os.Stderr
	if err := setup.Run(); err != nil {
		return fmt.Errorf("gh auth setup-git failed: %w", err)
	}

	status := exec.Command(gh, "auth", "status", "--hostname", githubHost)
	status.Env = ghEnv()
	status.Stdout = os.Stdout
	status.Stderr = os.Stderr
	return status.Run()
}
