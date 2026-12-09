package lanapi

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMachineAccessRequiresPeerTLSAndToken(t *testing.T) {
	c := testConfig()
	handler := c.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, test := range []struct {
		name, remote, authorization, origin string
		secure                              bool
		want                                int
	}{
		{"valid", "127.0.0.1:1234", "Bearer " + testToken, "", true, 204},
		{"wrong peer", "192.0.2.2:1234", "Bearer " + testToken, "", true, 403},
		{"no token", "127.0.0.1:1234", "", "", true, 401},
		{"bad token", "127.0.0.1:1234", "Bearer " + strings.Repeat("B", 43), "", true, 401},
		{"plain HTTP", "127.0.0.1:1234", "Bearer " + testToken, "", false, 401},
		{"browser origin", "127.0.0.1:1234", "Bearer " + testToken, "https://example.invalid", true, 403},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "https://127.0.0.1:9443/api/v1/health?token="+testToken, nil)
			r.RemoteAddr = test.remote
			r.Header.Set("Authorization", test.authorization)
			r.Header.Set("X-Forwarded-For", "127.0.0.1")
			r.Header.Set("Forwarded", "for=127.0.0.1")
			r.AddCookie(&http.Cookie{Name: "tapepilot_session", Value: testToken})
			if test.origin != "" {
				r.Header.Set("Origin", test.origin)
			}
			if test.secure {
				r.TLS = &tls.ConnectionState{}
			} else {
				r.TLS = nil
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != test.want {
				t.Fatal(w.Code, w.Body.String())
			}
			if test.want != 204 {
				var result struct {
					Error struct {
						RequestID string `json:"request_id"`
					}
				}
				json.Unmarshal(w.Body.Bytes(), &result)
				if result.Error.RequestID == "" {
					t.Fatal("missing request id")
				}
			}
		})
	}
	r := httptest.NewRequest("GET", "https://127.0.0.1/api/v1/health", nil)
	r.RemoteAddr = "127.0.0.1:123"
	r.TLS = &tls.ConnectionState{}
	r.Header.Add("Authorization", "Bearer "+testToken)
	r.Header.Add("Authorization", "Bearer "+testToken)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("duplicate credentials accepted")
	}
}
func TestDirectTLSListenerChecksActualPeer(t *testing.T) {
	for _, allow := range []string{"127.0.0.1", "192.0.2.5"} {
		c := testConfig()
		c.AllowedClientIP = allow
		server := httptest.NewTLSServer(c.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })))
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/health", nil)
		req.Header.Set("Authorization", "Bearer "+testToken)
		req.Header.Set("X-Forwarded-For", allow)
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		server.Close()
		want := 204
		if allow != "127.0.0.1" {
			want = 403
		}
		if response.StatusCode != want {
			t.Fatal(response.StatusCode)
		}
	}
}
