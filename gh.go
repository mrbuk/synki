package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const ghReleasesLatest = "https://api.github.com/repos/cli/cli/releases/latest"

var httpClient = &http.Client{Timeout: 5 * time.Minute}

// ensureGH makes sure the gh CLI is installed at ~/bin/gh and returns its path.
func ensureGH() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	binDir := filepath.Join(home, "bin")
	ghPath := filepath.Join(binDir, "gh")

	if info, err := os.Stat(ghPath); err == nil && info.Mode().Perm()&0o100 != 0 {
		fmt.Printf("gh CLI already installed at %s\n", ghPath)
		warnIfNotOnPath(binDir)
		return ghPath, nil
	}

	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", err
	}

	fmt.Println("Downloading gh CLI ...")
	asset, err := latestGHAsset()
	if err != nil {
		return "", err
	}

	zipPath, err := downloadToTemp(asset.BrowserDownloadURL)
	if err != nil {
		return "", err
	}
	defer os.Remove(zipPath)

	if err := extractGH(zipPath, ghPath); err != nil {
		return "", err
	}

	fmt.Printf("Installed gh CLI to %s\n", ghPath)
	warnIfNotOnPath(binDir)
	return ghPath, nil
}

// warnIfNotOnPath prints instructions for adding ~/bin to $PATH when it is
// missing from the current environment.
func warnIfNotOnPath(binDir string) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == binDir {
			return
		}
	}
	fmt.Printf(`
Note: %s is not in your $PATH. Add it for the current shell with:

  export PATH="$HOME/bin:$PATH"

To make it permanent, add that line to your shell profile, e.g. for zsh:

  echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
  source ~/.zshrc

`, binDir)
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// latestGHAsset finds the macOS zip asset for this machine's architecture in
// the latest cli/cli release.
func latestGHAsset() (*ghAsset, error) {
	req, err := http.NewRequest(http.MethodGet, ghReleasesLatest, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching gh release info: %s", resp.Status)
	}

	var release struct {
		TagName string    `json:"tag_name"`
		Assets  []ghAsset `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}

	suffix := fmt.Sprintf("macOS_%s.zip", runtime.GOARCH)
	for i := range release.Assets {
		if strings.HasSuffix(release.Assets[i].Name, suffix) {
			fmt.Printf("Found gh %s (%s)\n", release.TagName, release.Assets[i].Name)
			return &release.Assets[i], nil
		}
	}
	return nil, fmt.Errorf("no gh release asset found matching *%s", suffix)
}

func downloadToTemp(url string) (string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading %s: %s", url, resp.Status)
	}

	tmp, err := os.CreateTemp("", "synki-gh-*.zip")
	if err != nil {
		return "", err
	}
	defer tmp.Close()

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

// extractGH pulls the bin/gh binary out of the release zip and writes it to dest.
func extractGH(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, "/bin/gh") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
	return fmt.Errorf("bin/gh not found in %s", zipPath)
}
