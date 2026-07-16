package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// runClientAddSecret prompts for the token created on the host laptop and
// stores it in the macOS Keychain via the security command.
func runClientAddSecret() error {
	if _, err := ensureGH(); err != nil {
		return err
	}

	token, err := readSecret("Paste the token from the host laptop: ")
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("no token entered")
	}

	if err := keychainStore(keychainService, token); err != nil {
		return err
	}
	fmt.Printf("Token stored in the macOS Keychain (service %q).\n", keychainService)
	fmt.Println("Next: synki client login")
	return nil
}

// runClientLogin fetches the token from the Keychain via the security command
// and logs the gh CLI in with it.
func runClientLogin() error {
	gh, err := ensureGH()
	if err != nil {
		return err
	}

	token, err := keychainFetch(keychainService)
	if err != nil {
		return fmt.Errorf("fetching token from Keychain: %w (run 'synki client add-secret' first)", err)
	}

	fmt.Println("Logging in to GitHub with the token from the Keychain ...")
	login := exec.Command(gh, "auth", "login", "--hostname", githubHost, "--git-protocol", "https", "--with-token")
	login.Stdin = strings.NewReader(token)
	login.Stdout = os.Stdout
	login.Stderr = os.Stderr
	if err := login.Run(); err != nil {
		return fmt.Errorf("gh auth login failed: %w", err)
	}

	// Make plain git use gh as credential helper for github.com.
	setup := exec.Command(gh, "auth", "setup-git", "--hostname", githubHost)
	setup.Stdout = os.Stdout
	setup.Stderr = os.Stderr
	if err := setup.Run(); err != nil {
		return fmt.Errorf("gh auth setup-git failed: %w", err)
	}

	status := exec.Command(gh, "auth", "status", "--hostname", githubHost)
	status.Stdout = os.Stdout
	status.Stderr = os.Stderr
	return status.Run()
}
