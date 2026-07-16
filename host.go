package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// Neither classic nor fine-grained tokens can be created via the GitHub API,
// so the host flow opens the matching creation page in the browser.
const (
	newClassicTokenURL     = "https://github.com/settings/tokens/new?description=synki-client&scopes=repo,read:org,workflow"
	newFineGrainedTokenURL = "https://github.com/settings/personal-access-tokens/new?name=synki-client"
)

// runHost logs the host laptop in via the browser flow (which handles Entra ID
// SSO), then walks the user through creating a token (classic or fine-grained)
// and displays it after validating it against the GitHub API.
func runHost(tokenType string) error {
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

	if tokenType == "" {
		tokenType, err = chooseTokenType()
		if err != nil {
			return err
		}
	}

	fmt.Printf("\n== Step 2: Create a %s token for the client laptop ==\n", tokenType)
	fmt.Println("GitHub does not allow creating tokens via the API, so a browser")
	fmt.Println("window will open with the token form pre-filled.")
	tokenURL := newClassicTokenURL
	if tokenType == "fine-grained" {
		tokenURL = newFineGrainedTokenURL
		fmt.Println("  1. Pick the resource owner (your org for org repos) and the")
		fmt.Println("     repositories the client needs.")
		fmt.Println("  2. Grant at least 'Contents: Read and write' repository access")
		fmt.Println("     (add 'Metadata: Read' is selected automatically).")
		fmt.Println("  3. Click 'Generate token'. Org-owned tokens may need approval")
		fmt.Println("     by an org admin before they work.")
		fmt.Println("  4. Copy the token and paste it below.")
	} else {
		fmt.Println("  1. Review the scopes (repo, read:org, workflow) and expiration.")
		fmt.Println("  2. Click 'Generate token'.")
		fmt.Println("  3. If your org enforces SSO, click 'Configure SSO' next to the")
		fmt.Println("     new token and authorize it for your organization.")
		fmt.Println("  4. Copy the token and paste it below.")
	}
	if err := exec.Command("open", tokenURL).Run(); err != nil {
		fmt.Printf("Could not open a browser; visit manually:\n  %s\n", tokenURL)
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

func chooseTokenType() (string, error) {
	fmt.Print("\nToken type? [1] classic (default)  [2] fine-grained: ")
	line, err := bufReadLine()
	if err != nil {
		return "", err
	}
	switch strings.TrimSpace(line) {
	case "", "1", "classic":
		return "classic", nil
	case "2", "fine-grained", "finegrained":
		return "fine-grained", nil
	}
	return "", fmt.Errorf("unknown token type %q", strings.TrimSpace(line))
}

// validateToken checks the token against the GitHub API and returns the login
// it belongs to.
func validateToken(token string) (string, error) {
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

	// Classic tokens report their scopes in this header; fine-grained tokens
	// (github_pat_*) have per-repository permissions instead and omit it.
	if strings.HasPrefix(token, "ghp_") {
		if scopes := resp.Header.Get("X-Oauth-Scopes"); scopes != "" && !strings.Contains(scopes, "repo") {
			fmt.Printf("Warning: token is missing the 'repo' scope (has: %s)\n", scopes)
		}
	}
	return user.Login, nil
}
