// synki synchronizes GitHub access between two macOS laptops:
//
//   - Host (full network access): logs in to GitHub via the typical browser
//     login and creates a fine-grained token to hand over to the client.
//   - Client (restricted): stores that token in the macOS Keychain via the
//     `security` command and uses it to log in to the gh CLI.
//
// All modes install the gh CLI to ~/bin first.
package main

import (
	"fmt"
	"os"
	"runtime"
)

const (
	keychainService = "synki-github-token"
	githubHost      = "github.com"
)

func usage() {
	fmt.Fprintf(os.Stderr, `synki - sync GitHub repo access between two macOS laptops

Usage:
  synki install              Download and install the gh CLI to ~/bin
  synki host create-secret   Browser login, then create a fine-grained token
                             for the client laptop and display it encrypted
                             with a passphrase (safe to share via any channel)
  synki client add-secret    Decrypt the host's encrypted token block with the
                             passphrase and store the token in the macOS
                             Keychain (via the security command)
  synki client login         Log in to gh with the token fetched from the
                             Keychain (via the security command)
  synki proxy configure      Ask for NTLM proxy credentials (username defaults
                             to $USER) and store the password in the Keychain;
                             reading it back requires your macOS login password
  synki proxy run            Run a local NTLM proxy (gontlm-proxy) with the
                             stored credentials; flags:
                               --bind    listen address (default 127.0.0.1:3128)
                               --proxy   upstream proxy URL (default: system
                                         proxy settings)
                               --verbose enable verbose logging

Global flags:
  -use-env-proxy             gh commands wrapped by synki use the
                             HTTPS_PROXY/HTTP_PROXY environment variables
                             instead of the local proxy (127.0.0.1:3128)
`)
}

func main() {
	if runtime.GOOS != "darwin" {
		fmt.Fprintln(os.Stderr, "synki: this tool only supports macOS")
		os.Exit(1)
	}
	// The global -use-env-proxy flag may appear anywhere on the command line.
	args := make([]string, 0, len(os.Args)-1)
	for _, a := range os.Args[1:] {
		if a == "-use-env-proxy" || a == "--use-env-proxy" {
			useEnvProxy = true
			continue
		}
		args = append(args, a)
	}
	if len(args) < 1 {
		usage()
		os.Exit(2)
	}

	var err error
	switch args[0] {
	case "install":
		_, err = ensureGH()
	case "host":
		if len(args) < 2 {
			usage()
			os.Exit(2)
		}
		switch args[1] {
		case "create-secret":
			err = runHostCreateSecret()
		default:
			usage()
			os.Exit(2)
		}
	case "client":
		if len(args) < 2 {
			usage()
			os.Exit(2)
		}
		switch args[1] {
		case "add-secret":
			err = runClientAddSecret()
		case "login":
			err = runClientLogin()
		default:
			usage()
			os.Exit(2)
		}
	case "proxy":
		if len(args) < 2 {
			usage()
			os.Exit(2)
		}
		switch args[1] {
		case "configure":
			err = runProxyConfigure()
		case "run":
			err = runProxyRun(args[2:])
		default:
			usage()
			os.Exit(2)
		}
	case "help", "-h", "--help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "synki: %v\n", err)
		os.Exit(1)
	}
}
