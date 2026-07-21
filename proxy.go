package main

import (
	"flag"
	"fmt"
	"os/user"
	"strings"

	ntlm "github.com/bdwyertech/gontlm-proxy/pkg"
)

const (
	proxyKeychainService = "synki-proxy"
	defaultProxyBind     = "127.0.0.1:3128"
)

// runProxyConfigure asks for the NTLM proxy credentials and stores the
// password in the macOS Keychain. The item is created without any trusted
// applications, so every read is gated by a macOS prompt for the user's
// login password.
func runProxyConfigure() error {
	u, err := user.Current()
	if err != nil {
		return err
	}

	username, err := readLine(fmt.Sprintf("Proxy username [%s]: ", u.Username))
	if err != nil {
		return err
	}
	if username == "" {
		username = u.Username
	}

	password, err := readSecret("Proxy password: ")
	if err != nil {
		return err
	}
	if password == "" {
		return fmt.Errorf("no password entered")
	}

	if err := keychainStoreProtected(proxyKeychainService, username, password); err != nil {
		return err
	}

	fmt.Printf("Stored proxy credentials for %q in the Keychain (service %q).\n", username, proxyKeychainService)
	fmt.Println("Reading them back (synki proxy run) will require your macOS login password.")
	return nil
}

// runProxyRun starts the local gontlm-proxy with the credentials stored by
// `synki proxy configure`.
func runProxyRun(args []string) error {
	fs := flag.NewFlagSet("synki proxy run", flag.ContinueOnError)
	bind := fs.String("bind", defaultProxyBind, "address (host:port) the proxy listens on")
	upstream := fs.String("proxy", "", "upstream NTLM proxy URL (default: macOS system proxy settings)")
	verbose := fs.Bool("verbose", false, "enable verbose logging")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	username, err := keychainFindAccount(proxyKeychainService)
	if err != nil {
		return fmt.Errorf("no proxy credentials found, run 'synki proxy configure' first: %w", err)
	}

	fmt.Println("Fetching the proxy password from the Keychain; macOS will ask for your login password ...")
	password, err := keychainFetch(proxyKeychainService, username)
	if err != nil {
		return err
	}

	// NTLM credentials are commonly given as DOMAIN\user.
	ntlm.ProxyUser = username
	if domain, user, ok := strings.Cut(username, `\`); ok {
		ntlm.ProxyDomain = domain
		ntlm.ProxyUser = user
	}
	ntlm.ProxyPass = password
	ntlm.ProxyVerbose = *verbose
	if *upstream != "" {
		ntlm.ProxyServer = *upstream
	}
	// gontlm-proxy expects the bind address as a URL.
	if strings.Contains(*bind, "://") {
		ntlm.ProxyBind = *bind
	} else {
		ntlm.ProxyBind = "http://" + *bind
	}

	ntlm.Run() // blocks until interrupted
	return nil
}
