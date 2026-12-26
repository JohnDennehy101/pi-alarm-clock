package auth

import (
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestServerDNSNames(t *testing.T) {
	tests := []struct {
		name     string
		hostname string
		want     []string
	}{
		{
			name:     "empty hostname keeps fixed names only",
			hostname: "",
			want:     []string{"pi-alarm-clock.local", "localhost"},
		},
		{
			name:     "bare hostname added in both forms",
			hostname: "raspberry-pi-3",
			want:     []string{"pi-alarm-clock.local", "localhost", "raspberry-pi-3", "raspberry-pi-3.local"},
		},
		{
			name:     "hostname is normalised",
			hostname: " Raspberry-Pi-3. ",
			want:     []string{"pi-alarm-clock.local", "localhost", "raspberry-pi-3", "raspberry-pi-3.local"},
		},
		{
			name:     "hostname already carrying .local is not doubled",
			hostname: "raspberry-pi-3.local",
			want:     []string{"pi-alarm-clock.local", "localhost", "raspberry-pi-3.local"},
		},
		{
			name:     "hostname matching a fixed name is not duplicated",
			hostname: "localhost",
			want:     []string{"pi-alarm-clock.local", "localhost", "localhost.local"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := serverDNSNames(tt.hostname)
			if !slices.Equal(got, tt.want) {
				t.Errorf("serverDNSNames(%q) = %v, want %v", tt.hostname, got, tt.want)
			}
		})
	}
}

func generateTestCert(t *testing.T, hostname string) *x509.Certificate {
	t.Helper()

	dir := t.TempDir()
	certFile := filepath.Join(dir, "server.crt")
	keyFile := filepath.Join(dir, "server.key")

	if err := generateServerCert(certFile, keyFile, hostname); err != nil {
		t.Fatalf("generateServerCert() error = %v", err)
	}

	pemBytes, err := os.ReadFile(certFile)
	if err != nil {
		t.Fatalf("reading generated cert: %v", err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		t.Fatal("generated cert is not valid PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parsing generated cert: %v", err)
	}

	keyInfo, err := os.Stat(keyFile)
	if err != nil {
		t.Fatalf("stat generated key: %v", err)
	}
	if keyInfo.Mode().Perm() != 0o600 {
		t.Errorf("key file mode = %o, want 600", keyInfo.Mode().Perm())
	}

	return cert
}

func TestGenerateServerCertHostnameSANs(t *testing.T) {
	cert := generateTestCert(t, "raspberry-pi-3")

	// VerifyHostname implements the same SAN matching the app's
	// certificate validator relies on.
	for _, host := range []string{"raspberry-pi-3", "raspberry-pi-3.local", "pi-alarm-clock.local", "localhost"} {
		if err := cert.VerifyHostname(host); err != nil {
			t.Errorf("VerifyHostname(%q) = %v, want nil", host, err)
		}
	}
	if err := cert.VerifyHostname("unrelated-example.com"); err == nil {
		t.Error("VerifyHostname(\"unrelated-example.com\") = nil, want error")
	}

	if !slices.ContainsFunc(cert.IPAddresses, func(ip net.IP) bool { return ip.String() == "127.0.0.1" }) {
		t.Error("generated cert missing 127.0.0.1 IP SAN")
	}
}

func TestEnsureServerCertGeneratesThenReuses(t *testing.T) {
	dir := t.TempDir()

	certFile, keyFile, fingerprint, err := EnsureServerCert(dir, "raspberry-pi-3")
	if err != nil {
		t.Fatalf("EnsureServerCert() error = %v", err)
	}
	if fingerprint == "" {
		t.Fatal("EnsureServerCert() returned empty fingerprint")
	}

	_, _, fingerprint2, err := EnsureServerCert(dir, "raspberry-pi-3")
	if err != nil {
		t.Fatalf("second EnsureServerCert() error = %v", err)
	}
	if fingerprint2 != fingerprint {
		t.Errorf("fingerprint changed across calls: %q then %q", fingerprint, fingerprint2)
	}

	if _, err := os.Stat(certFile); err != nil {
		t.Errorf("cert file missing: %v", err)
	}
	if _, err := os.Stat(keyFile); err != nil {
		t.Errorf("key file missing: %v", err)
	}
}

func TestEnsureServerCertCorruptState(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "server.crt"), []byte("orphan"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, _, err := EnsureServerCert(dir, "raspberry-pi-3"); err == nil {
		t.Error("EnsureServerCert() with cert but no key = nil error, want corrupt-state error")
	}
}
