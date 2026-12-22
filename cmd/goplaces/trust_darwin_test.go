//go:build !ios && go1.27

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLITrustBundle(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "goplaces")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"places":[{"id":"fixture"}]}`))
	}))
	defer server.Close()

	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := server.Certificate()
	ca := &x509.Certificate{
		IsCA: true, BasicConstraintsValid: true,
		NotBefore: cert.NotBefore, NotAfter: cert.NotAfter,
	}
	other, err := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		root   []byte
		wantOK bool
	}{
		{"configured", cert.Raw, true},
		{"unrelated", other, false},
		{"unset", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), binary, "search", "coffee", "--json", "--api-key=test-key", "--base-url="+server.URL)
			cmd.Env = []string{"HOME=" + dir}
			if tc.root != nil {
				path := filepath.Join(t.TempDir(), "root.pem")
				data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tc.root})
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				cmd.Env = append(cmd.Env, "SSL_CERT_FILE="+path)
			}
			out, err := cmd.CombinedOutput()
			if tc.wantOK {
				if err != nil || !bytes.Contains(out, []byte("fixture")) {
					t.Fatalf("expected search result: %v\n%s", err, out)
				}
			} else if err == nil || !bytes.Contains(out, []byte("x509:")) {
				t.Fatalf("expected certificate error: %v\n%s", err, out)
			}
		})
	}
}
