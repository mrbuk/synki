package main

import (
	"slices"
	"strings"
	"testing"
)

func TestGHEnvDefaultUsesLocalProxy(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://corp-proxy:8080")
	t.Setenv("http_proxy", "http://corp-proxy:8080")
	t.Setenv("NO_PROXY", "internal.example.com")
	useEnvProxy = false

	env := ghEnv()

	want := "http://" + defaultProxyBind
	if !slices.Contains(env, "HTTPS_PROXY="+want) || !slices.Contains(env, "HTTP_PROXY="+want) {
		t.Errorf("ghEnv() does not point at the local proxy %s: %v", want, proxyVars(env))
	}
	if !slices.Contains(env, "NO_PROXY=internal.example.com") {
		t.Errorf("ghEnv() did not keep NO_PROXY: %v", proxyVars(env))
	}
	for _, kv := range proxyVars(env) {
		key, _, _ := strings.Cut(kv, "=")
		if strings.ToUpper(key) != "NO_PROXY" && !strings.HasSuffix(kv, "="+want) {
			t.Errorf("ghEnv() kept foreign proxy variable %q", kv)
		}
	}
}

func TestGHEnvPassthrough(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://corp-proxy:8080")
	useEnvProxy = true
	defer func() { useEnvProxy = false }()

	env := ghEnv()

	if !slices.Contains(env, "HTTPS_PROXY=http://corp-proxy:8080") {
		t.Errorf("ghEnv() with --use-env-proxy did not keep HTTPS_PROXY: %v", proxyVars(env))
	}
}

func proxyVars(env []string) (vars []string) {
	for _, kv := range env {
		key, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(key) {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY":
			vars = append(vars, kv)
		}
	}
	return vars
}
