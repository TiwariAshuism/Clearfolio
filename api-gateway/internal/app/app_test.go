package app

import "testing"

func TestProxyFromEnvFallback(t *testing.T) {
	t.Setenv("LEDGER_SERVICE_URL", "")

	targetURL, _, err := proxyFromEnv("LEDGER_SERVICE_URL", "http://localhost:8082")
	if err != nil {
		t.Fatalf("proxyFromEnv: %v", err)
	}
	if got, want := targetURL.String(), "http://localhost:8082"; got != want {
		t.Fatalf("url = %q, want %q", got, want)
	}
}

func TestProxyFromEnvOverride(t *testing.T) {
	t.Setenv("LEDGER_SERVICE_URL", "http://ledger-service:8082")

	targetURL, _, err := proxyFromEnv("LEDGER_SERVICE_URL", "http://localhost:8082")
	if err != nil {
		t.Fatalf("proxyFromEnv: %v", err)
	}
	if got, want := targetURL.String(), "http://ledger-service:8082"; got != want {
		t.Fatalf("url = %q, want %q", got, want)
	}
}
