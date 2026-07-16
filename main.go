// synki synchronizes GitHub access between two macOS laptops:
//
//   - Host (full network access, Entra ID user): logs in to GitHub via the
//     browser flow and creates a classic token to hand over to the client.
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
  synki host [type]          Browser (Entra ID) login, then create and display
                             a token for the client laptop; type is "classic"
                             or "fine-grained" (asked interactively if omitted)
  synki client add-secret    Store the host's token in the macOS Keychain
                             (via the security command)
  synki client login         Log in to gh with the token fetched from the
                             Keychain (via the security command)
`)
}

func main() {
	if runtime.GOOS != "darwin" {
		fmt.Fprintln(os.Stderr, "synki: this tool only supports macOS")
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "install":
		_, err = ensureGH()
	case "host":
		tokenType := ""
		if len(os.Args) > 2 {
			tokenType = os.Args[2]
			if tokenType != "classic" && tokenType != "fine-grained" {
				fmt.Fprintf(os.Stderr, "synki: unknown token type %q (use classic or fine-grained)\n", tokenType)
				os.Exit(2)
			}
		}
		err = runHost(tokenType)
	case "client":
		if len(os.Args) < 3 {
			usage()
			os.Exit(2)
		}
		switch os.Args[2] {
		case "add-secret":
			err = runClientAddSecret()
		case "login":
			err = runClientLogin()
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
