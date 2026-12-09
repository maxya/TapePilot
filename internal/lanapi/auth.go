package lanapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/auth"
)

// Wrap accepts one exact TCP peer and an independently supplied bearer secret.
// Forwarded addresses, browser cookies and query strings confer no authority.
func (c Config) Wrap(next http.Handler) http.Handler {
	allowed, _ := netip.ParseAddr(c.AllowedClientIP)
	expected, _ := hex.DecodeString(c.TokenSHA256)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", uuid.NewString())
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		peer, parseErr := netip.ParseAddr(host)
		if err != nil || parseErr != nil || peer.Unmap() != allowed.Unmap() {
			auth.WriteError(w, r, 403, "CLIENT_IP_REJECTED", "Client address is not allowed")
			return
		}
		values := r.Header.Values("Authorization")
		token := ""
		if len(values) == 1 && strings.HasPrefix(values[0], "Bearer ") {
			token = strings.TrimPrefix(values[0], "Bearer ")
		}
		raw, decodeErr := base64.RawURLEncoding.DecodeString(token)
		actual := sha256.Sum256([]byte(token))
		if r.TLS == nil || decodeErr != nil || len(raw) != 32 || len(token) != 43 || subtle.ConstantTimeCompare(expected, actual[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="TapePilot"`)
			auth.WriteError(w, r, 401, "API_TOKEN_REQUIRED", "A valid API bearer token is required")
			return
		}
		if len(r.Header.Values("Origin")) != 0 || r.Method == http.MethodOptions || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			auth.WriteError(w, r, 403, "BROWSER_REQUEST_REJECTED", "Use a direct machine API client")
			return
		}
		next.ServeHTTP(w, r)
	})
}
