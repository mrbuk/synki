package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// Fine-grained tokens cannot be created via the GitHub API, so the host flow
// opens the creation page in the browser.
const newFineGrainedTokenURL = "https://github.com/settings/personal-access-tokens/new?name=synki-client"

// runHost logs the host laptop in via the browser flow (which handles Entra ID
// SSO), then walks the user through creating a fine-grained token and displays
// it after validating it against the GitHub API.
func runHost() error {
	gh, err := ensureGH()
	if err != nil {
		return err
	}

	fmt.Println("\n== Step 1: GitHub login (browser flow, supports Entra ID SSO) ==")
	login := exec.Command(gh, "auth", "login", "--hostname", githubHost, "--git-protocol", "https", "--web")
	login.Stdin = os.Stdin
	login.Stdout = os.Stdout
	login.Stderr = os.Stderr
	if err := login.Run(); err != nil {
		return fmt.Errorf("gh auth login failed: %w", err)
	}

	fmt.Println("\n== Step 2: Create a fine-grained token for the client laptop ==")
	fmt.Println("GitHub does not allow creating tokens via the API, so a browser")
	fmt.Println("window will open with the token form pre-filled.")
	fmt.Println("  1. Pick the resource owner (your org for org repos) and the")
	fmt.Println("     repositories the client needs.")
	fmt.Println("  2. Grant at least 'Contents: Read and write' repository access")
	fmt.Println("     ('Metadata: Read' is selected automatically).")
	fmt.Println("  3. Click 'Generate token'. Org-owned tokens may need approval")
	fmt.Println("     by an org admin before they work.")
	fmt.Println("  4. Copy the token and paste it below.")
	if err := exec.Command("open", newFineGrainedTokenURL).Run(); err != nil {
		fmt.Printf("Could not open a browser; visit manually:\n  %s\n", newFineGrainedTokenURL)
	}

	token, err := readSecret("\nPaste the generated token: ")
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("no token entered")
	}

	login2, err := validateToken(token)
	if err != nil {
		return fmt.Errorf("token validation failed: %w", err)
	}

	fmt.Println("\n=====================================================")
	fmt.Printf("Token is valid (GitHub user: %s)\n\n", login2)
	fmt.Printf("  %s\n\n", token)
	fmt.Println("Transfer it to the client laptop and run there:")
	fmt.Println("  synki client add-secret")
	fmt.Println("  synki client login")
	fmt.Println("=====================================================")
	return nil
}

// validateToken checks the token against the GitHub API and returns the login
// it belongs to.
func validateToken(token string) (string, error) {
	// Fine-grained tokens carry the github_pat_ prefix; anything else is
	// likely a classic or OAuth token pasted by mistake.
	if !strings.HasPrefix(token, "github_pat_") {
		fmt.Println("Warning: token does not look like a fine-grained token (expected github_pat_ prefix)")
	}

	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var user struct {
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return "", err
	}
	return user.Login, nil
}
