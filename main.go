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

	"github.com/spf13/cobra"
)

const (
	keychainService = "synki-github-token"
	githubHost      = "github.com"
)

// version is the synki release version, overridable at build time via
// -ldflags "-X main.version=...".
var version = "0.1"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "synki",
		Short: "Sync GitHub repo access between two macOS laptops",
		Long: `synki synchronizes GitHub access between two macOS laptops:

  - Host (full network access): logs in to GitHub via the typical browser
    login and creates a fine-grained token to hand over to the client.
  - Client (restricted): stores that token in the macOS Keychain via the
    security command and uses it to log in to the gh CLI.

Every command first ensures the gh CLI is available.`,
		Version:      version,
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if runtime.GOOS != "darwin" {
				return fmt.Errorf("this tool only supports macOS")
			}
			return nil
		},
	}

	root.PersistentFlags().BoolVar(&useEnvProxy, "use-env-proxy", false,
		"wrapped gh commands use the HTTPS_PROXY/HTTP_PROXY environment variables instead of the local proxy (127.0.0.1:3128)")
	// Registering the flag ourselves gives cobra's version handling the -v
	// shorthand.
	root.Flags().BoolP("version", "v", false, "print the synki version")

	root.AddCommand(newInstallCmd(), newHostCmd(), newClientCmd(), newProxyCmd())
	return root
}

func newInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: "Download and install the gh CLI to ~/bin",
		Long: `Installs gh only if it is not already present: an existing gh on $PATH or
at ~/bin/gh is reused. Otherwise the latest gh CLI release is downloaded
and the binary installed to ~/bin/gh.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := ensureGH()
			return err
		},
	}
}

func newHostCmd() *cobra.Command {
	host := &cobra.Command{
		Use:   "host",
		Short: "Commands for the host laptop (full network access)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	host.AddCommand(&cobra.Command{
		Use:   "create-secret",
		Short: "Create a fine-grained token and display it encrypted with a passphrase",
		Long: `Logs in to GitHub via the typical browser login, walks through creating a
fine-grained token, validates it, and displays it encrypted with a
passphrase so it can be shared with the client laptop via any channel.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHostCreateSecret()
		},
	})
	return host
}

func newClientCmd() *cobra.Command {
	client := &cobra.Command{
		Use:   "client",
		Short: "Commands for the client laptop (restricted)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	client.AddCommand(&cobra.Command{
		Use:   "add-secret",
		Short: "Decrypt the host's encrypted token block and store it in the macOS Keychain",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClientAddSecret()
		},
	})
	client.AddCommand(&cobra.Command{
		Use:   "login",
		Short: "Log in to gh with the token fetched from the Keychain",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClientLogin()
		},
	})
	return client
}

func newProxyCmd() *cobra.Command {
	proxy := &cobra.Command{
		Use:   "proxy",
		Short: "Local NTLM proxy for the wrapped gh commands",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	proxy.AddCommand(&cobra.Command{
		Use:   "configure",
		Short: "Store NTLM proxy credentials in the macOS Keychain",
		Long: `Asks for the proxy username (defaults to $USER) and password. The password
is stored in the Keychain without trusted applications, so reading it back
requires your macOS login password.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProxyConfigure()
		},
	})

	var bind, upstream string
	var verbose bool
	run := &cobra.Command{
		Use:   "run",
		Short: "Run the local NTLM proxy (gontlm-proxy) with the stored credentials",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProxyRun(bind, upstream, verbose)
		},
	}
	run.Flags().StringVar(&bind, "bind", defaultProxyBind, "address (host:port) the proxy listens on")
	run.Flags().StringVar(&upstream, "proxy", "", "upstream NTLM proxy URL (default: macOS system proxy settings)")
	run.Flags().BoolVar(&verbose, "verbose", false, "enable verbose logging")
	proxy.AddCommand(run)
	return proxy
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
