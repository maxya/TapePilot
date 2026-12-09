// Package lanapi protects the optional direct HTTPS administrative API.
package lanapi

import (
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/maxya/TapePilot/internal/hostfile"
	"io"
	"net"
	"net/netip"
	"path/filepath"
	"strconv"
	"strings"
)

var ErrConfig = errors.New("INVALID_LAN_API_CONFIG")

type Config struct {
	ListenAddress   string `json:"listen_address"`
	AllowedClientIP string `json:"allowed_client_ip"`
	TokenSHA256     string `json:"token_sha256"`
	TLSCertFile     string `json:"tls_cert_file"`
	TLSKeyFile      string `json:"tls_key_file"`
}

func Read(reader io.Reader, container bool) (Config, error) {
	var c Config
	raw, err := io.ReadAll(io.LimitReader(reader, 8193))
	if err != nil || len(raw) > 8192 {
		return c, ErrConfig
	}
	// Decode explicitly to reject duplicate keys and case-insensitive aliases.
	d := json.NewDecoder(strings.NewReader(string(raw)))
	opening, err := d.Token()
	if err != nil || opening != json.Delim('{') {
		return c, ErrConfig
	}
	fields := map[string]*string{"listen_address": &c.ListenAddress, "allowed_client_ip": &c.AllowedClientIP, "token_sha256": &c.TokenSHA256, "tls_cert_file": &c.TLSCertFile, "tls_key_file": &c.TLSKeyFile}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return c, ErrConfig
		}
		name, ok := key.(string)
		if !ok {
			return c, ErrConfig
		}
		target, ok := fields[name]
		if !ok {
			return c, ErrConfig
		}
		var value any
		if d.Decode(&value) != nil {
			return c, ErrConfig
		}
		text, ok := value.(string)
		if !ok {
			return c, ErrConfig
		}
		*target = text
		delete(fields, name)
	}
	if token, err := d.Token(); err != nil || token != json.Delim('}') {
		return c, ErrConfig
	}
	if _, err := d.Token(); err != io.EOF || len(fields) != 0 {
		return c, ErrConfig
	}
	return c, c.Validate(container)
}
func unicast(ip netip.Addr) bool {
	return ip.IsValid() && ip.Zone() == "" && !ip.Unmap().IsMulticast() && !ip.Unmap().IsUnspecified() && ip.Unmap().String() != "255.255.255.255"
}
func (c Config) Validate(container bool) error {
	host, port, err := net.SplitHostPort(c.ListenAddress)
	if err != nil {
		return ErrConfig
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || (!unicast(ip) && !(container && host == "0.0.0.0")) {
		return ErrConfig
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return ErrConfig
	}
	client, err := netip.ParseAddr(c.AllowedClientIP)
	if err != nil || !unicast(client) {
		return ErrConfig
	}
	digest, err := hex.DecodeString(c.TokenSHA256)
	if err != nil || len(digest) != 32 || c.TokenSHA256 != strings.ToLower(c.TokenSHA256) || strings.Trim(c.TokenSHA256, "0") == "" {
		return ErrConfig
	}
	for _, p := range []string{c.TLSCertFile, c.TLSKeyFile} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || strings.ContainsAny(p, "\x00\r\n") {
			return ErrConfig
		}
		for _, system := range []string{"/dev", "/proc", "/sys"} {
			if p == system || strings.HasPrefix(p, system+"/") {
				return ErrConfig
			}
		}
	}
	return nil
}

func Load(path string, container bool) (Config, error) {
	raw, err := hostfile.Read(path, 0137, 8192)
	if err != nil {
		return Config{}, err
	}
	return Read(strings.NewReader(string(raw)), container)
}

// TLSConfig loads credentials before any listener or scheduler starts.
func (c Config) TLSConfig() (*tls.Config, error) {
	certificate, certErr := hostfile.Read(c.TLSCertFile, 0, 1<<20)
	key, keyErr := hostfile.Read(c.TLSKeyFile, 0137, 1<<20)
	if certErr != nil || keyErr != nil {
		return nil, errors.New("LAN_API_TLS_CREDENTIALS_UNAVAILABLE")
	}
	cert, err := tls.X509KeyPair(certificate, key)
	if err != nil {
		return nil, errors.New("LAN_API_TLS_CREDENTIALS_UNAVAILABLE")
	}
	return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}, nil
}
