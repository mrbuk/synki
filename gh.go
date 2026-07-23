package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const ghReleasesLatest = "https://api.github.com/repos/cli/cli/releases/latest"

// httpClient is used for synki's own requests (gh download, token
// validation). It routes through the local synki proxy whenever one is
// running, so `synki install` works on the restricted client laptop; without
// a local proxy it falls back to the environment's proxy settings.
var httpClient = &http.Client{
	Timeout:   5 * time.Minute,
	Transport: &http.Transport{Proxy: preferLocalProxy},
}

func preferLocalProxy(req *http.Request) (*url.URL, error) {
	if localProxyRunning() {
		return url.Parse("http://" + defaultProxyBind)
	}
	return http.ProxyFromEnvironment(req)
}

var (
	localProxyOnce sync.Once
	localProxyUp   bool
)

// localProxyRunning reports whether the local synki proxy is listening. It is
// a variable so tests can stub it.
var localProxyRunning = func() bool {
	localProxyOnce.Do(func() {
		conn, err := net.DialTimeout("tcp", defaultProxyBind, time.Second)
		if err == nil {
			conn.Close()
			localProxyUp = true
		}
	})
	return localProxyUp
}

// useEnvProxy is set by the client commands' --use-env-proxy flag: wrapped gh
// commands then use the HTTPS_PROXY/HTTP_PROXY environment variables as-is
// instead of the local synki proxy.
var useEnvProxy bool

var proxyWarnOnce sync.Once

// ghEnv returns the environment for the gh commands wrapped by the client
// commands (the host runs gh with the environment as-is). When the local
// synki proxy is running, gh is pointed at it (http://127.0.0.1:3128) and
// proxy servers from the environment are replaced; NO_PROXY is kept. When it
// is not running — machines with direct network access work without one —
// synki only prints a warning and leaves the environment untouched.
// --use-env-proxy skips the local proxy even when it is running.
func ghEnv() []string {
	env := os.Environ()
	if useEnvProxy {
		return env
	}

	if !localProxyRunning() {
		proxyWarnOnce.Do(func() {
			fmt.Fprintf(os.Stderr, "Warning: no local proxy listening on %s; using the environment's proxy settings as-is.\n", defaultProxyBind)
			fmt.Fprintln(os.Stderr, "If GitHub is unreachable, start the proxy with 'synki proxy run'.")
		})
		return env
	}

	// Replace any proxy servers in the environment with the local one, but
	// keep NO_PROXY: hosts listed there bypass the proxy entirely.
	kept := env[:0]
	for _, kv := range env {
		key, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(key) {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY":
			continue
		}
		kept = append(kept, kv)
	}

	proxyURL := "http://" + defaultProxyBind
	return append(kept, "HTTP_PROXY="+proxyURL, "HTTPS_PROXY="+proxyURL)
}

// ensureGH returns the path to an existing gh CLI (on $PATH or at ~/bin/gh)
// and only downloads it to ~/bin/gh when none is installed yet.
func ensureGH() (string, error) {
	if existing, err := exec.LookPath("gh"); err == nil {
		fmt.Printf("gh CLI already installed at %s\n", existing)
		return existing, nil
	}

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
