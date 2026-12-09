package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/lanapi"
	"github.com/maxya/TapePilot/internal/store"
)

func lanFixture(t *testing.T) (*app.Runtime, lanapi.Config, string, *x509.CertPool) {
	t.Helper()
	settings := config.Default()
	settings.StateDir = filepath.Join(t.TempDir(), "state")
	runtime, err := app.Open(context.Background(), settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runtime.Store.Close() })
	dir := t.TempDir()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "synthetic localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	raw, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyRaw, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if err = os.WriteFile(certPath, certificate, 0644); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyRaw}), 0600); err != nil {
		t.Fatal(err)
	}
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.Addr().String()
	probe.Close()
	token := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("g", 32)))
	digest := sha256.Sum256([]byte(token))
	cfg := lanapi.Config{ListenAddress: addr, AllowedClientIP: "127.0.0.1", TokenSHA256: hex.EncodeToString(digest[:]), TLSCertFile: certPath, TLSKeyFile: keyPath}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(certificate)
	return runtime, cfg, token, roots
}
func localAddress(t *testing.T) string {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := probe.Addr().String()
	if err = probe.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

func TestLANServeTLSLifecycle(t *testing.T) {
	runtime, cfg, token, roots := lanFixture(t)
	browserAddress := localAddress(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- serveAt(ctx, browserAddress, false, runtime, runtime.Services(), &cfg) }()
	defer func() {
		cancel()
		select {
		case err := <-ended:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(8 * time.Second):
			t.Error("listener did not stop")
		}
	}()
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}}
	defer client.CloseIdleConnections()
	var response *http.Response
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		req, err := http.NewRequest("GET", "https://"+cfg.ListenAddress+"/api/v1/health", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		response, err = client.Do(req)
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if response == nil {
		t.Fatal("HTTPS listener unavailable")
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || response.TLS == nil || response.TLS.Version < tls.VersionTLS12 {
		t.Fatal("TLS health failed", response.StatusCode)
	}
	// The second interface still has its normal session/CSRF policy.
	req, _ := http.NewRequest("GET", "http://"+browserAddress+"/api/v1/volumes", nil)
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal("bearer bypassed browser authentication", response.StatusCode)
	}
}
func TestLANStartupFailureDoesNotRunQueuedJobs(t *testing.T) {
	runtime, cfg, _, _ := lanFixture(t)
	browserAddress := localAddress(t)
	job, err := runtime.Store.Enqueue(context.Background(), store.Job{Kind: domain.Inspect})
	if err != nil {
		t.Fatal(err)
	}
	cfg.TLSKeyFile = filepath.Join(t.TempDir(), "missing.key")
	if err = serveAt(context.Background(), browserAddress, false, runtime, runtime.Services(), &cfg); err == nil {
		t.Fatal("invalid TLS accepted")
	}
	current, err := runtime.Store.GetJob(context.Background(), job.ID)
	if err != nil || current.State != domain.Queued {
		t.Fatal(current, err)
	}
	// Every previously bound listener closes when a later listener cannot bind.
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	cfg.TLSKeyFile = filepath.Join(filepath.Dir(cfg.TLSCertFile), "key.pem")
	cfg.ListenAddress = occupied.Addr().String()
	if err = serveAt(context.Background(), browserAddress, false, runtime, runtime.Services(), &cfg); err == nil {
		t.Fatal("occupied listener accepted")
	}
	current, err = runtime.Store.GetJob(context.Background(), job.ID)
	if err != nil || current.State != domain.Queued {
		t.Fatal(current, err)
	}
	check, err := net.Listen("tcp", browserAddress)
	if err != nil {
		t.Fatal("browser listener leaked", err)
	}
	check.Close()
	if err = runLAN(context.Background(), "", "/nonexistent", false, []string{"version"}, io.Discard); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatal("LAN flag must only apply to serve", err)
	}
}
