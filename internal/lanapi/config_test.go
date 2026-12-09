package lanapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

const testToken = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func testConfig() Config {
	sum := sha256.Sum256([]byte(testToken))
	return Config{ListenAddress: "127.0.0.1:9443", AllowedClientIP: "127.0.0.1", TokenSHA256: hex.EncodeToString(sum[:]), TLSCertFile: "/tmp/fixture.crt", TLSKeyFile: "/tmp/fixture.key"}
}
func TestStrictLANConfiguration(t *testing.T) {
	c := testConfig()
	raw, _ := json.Marshal(c)
	for _, invalid := range []string{
		string(raw) + " {}", strings.Replace(string(raw), `"listen_address":`, `"Listen_address":`, 1), strings.Replace(string(raw), `"listen_address":`, `"listen_address":"127.0.0.1:9443","listen_address":`, 1), strings.Replace(string(raw), `"allowed_client_ip":"127.0.0.1"`, `"allowed_client_ip":null`, 1),
	} {
		if _, err := Read(strings.NewReader(invalid), false); err == nil {
			t.Fatal("invalid config accepted", invalid)
		}
	}
	if _, err := Read(strings.NewReader(string(raw)), false); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Config){
		func(c *Config) { c.ListenAddress = "0.0.0.0:9443" }, func(c *Config) { c.ListenAddress = ":9443" }, func(c *Config) { c.ListenAddress = "localhost:9443" }, func(c *Config) { c.ListenAddress = "127.0.0.1:0" }, func(c *Config) { c.ListenAddress = "[::]:9443" }, func(c *Config) { c.AllowedClientIP = "192.168.1.0/24" }, func(c *Config) { c.AllowedClientIP = "0.0.0.0" }, func(c *Config) { c.AllowedClientIP = "224.0.0.1" }, func(c *Config) { c.TokenSHA256 = strings.Repeat("0", 64) }, func(c *Config) { c.TokenSHA256 = strings.ToUpper(c.TokenSHA256) }, func(c *Config) { c.TLSKeyFile = "/dev/null" }, func(c *Config) { c.TLSCertFile = "relative" },
	} {
		next := c
		mutate(&next)
		if next.Validate(false) == nil {
			t.Fatal("invalid settings accepted", next)
		}
	}
	c.ListenAddress = "0.0.0.0:9443"
	if err := c.Validate(true); err != nil {
		t.Fatal(err)
	}
}
func TestConfigAndKeyRequirePrivateRegularFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lan.json")
	raw, _ := json.Marshal(testConfig())
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, false); err != nil {
		t.Fatal(err)
	}
	os.Chmod(path, 0644)
	if _, err := Load(path, false); err == nil {
		t.Fatal("public token digest config accepted")
	}
	link := filepath.Join(dir, "link")
	os.Symlink(path, link)
	fifo := filepath.Join(dir, "fifo")
	unix.Mkfifo(fifo, 0600)
	for _, p := range []string{dir, link, fifo} {
		if _, err := Load(p, false); err == nil {
			t.Fatal("nonregular config accepted")
		}
	}
}

func TestConfigRejectsAncestorAliasesAndMappedWildcard(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(real, "lan.json")
	raw, _ := json.Marshal(testConfig())
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(filepath.Join(alias, "lan.json"), false); err == nil {
		t.Fatal("ancestor alias accepted")
	}
	if _, err := Load("/dev/fictional-never-open", false); err == nil {
		t.Fatal("device namespace accepted")
	}
	c := testConfig()
	c.ListenAddress = "[::ffff:0.0.0.0]:9443"
	if c.Validate(false) == nil || c.Validate(true) == nil {
		t.Fatal("mapped wildcard accepted")
	}
	for _, address := range []string{"::ffff:0.0.0.0", "::ffff:224.0.0.1", "::ffff:255.255.255.255"} {
		c = testConfig()
		c.AllowedClientIP = address
		if c.Validate(false) == nil {
			t.Fatal("mapped nonunicast accepted", address)
		}
	}
}
