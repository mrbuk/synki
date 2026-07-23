package main

import (
	"os/exec"
	"testing"
)

// TestAccountRoundTrip checks that an account name survives being stored and
// read back via keychainFindAccount, including domain accounts (DOMAIN\user)
// whose backslash the security attribute dump escapes.
func TestAccountRoundTrip(t *testing.T) {
	const svc = "synki-proxy-selftest"
	del := func(acct string) {
		_ = exec.Command("security", "delete-generic-password", "-a", acct, "-s", svc).Run()
	}
	for _, acct := range []string{`CORP\testuser`, "plainuser", `DOM\jane.doe`} {
		if err := keychainStoreProtected(svc, acct, "s3cr3t!"); err != nil {
			t.Fatalf("store %q: %v", acct, err)
		}
		got, err := keychainFindAccount(svc)
		if err != nil {
			t.Errorf("findAccount for %q: %v", acct, err)
		} else if got != acct {
			t.Errorf("account round trip: stored %q, findAccount returned %q", acct, got)
		}
		del(acct)
	}
}
