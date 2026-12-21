package route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Regression: Echo >= 4.16 ignores X-Forwarded-For in RealIP() unless IPExtractor is set, which would make
// every request proxied by the gateway (peer 127.0.0.1) look like loopback and skip JWT.
func TestV2LoopbackSkipper(t *testing.T) {
	router := InitV2Router()

	tests := []struct {
		name       string
		remoteAddr string
		xff        string
		wantAuth   bool // true: JWT is enforced (no token => 401)
	}{
		{"gateway proxies a LAN client", "127.0.0.1:5000", "192.168.1.50", true},
		{"gateway appends LAN peer after spoofed loopback", "127.0.0.1:5000", "127.0.0.1, 192.168.1.50", true},
		{"gateway proxies an IPv6 client", "127.0.0.1:5000", "2001:db8::1", true},
		{"direct LAN peer", "192.168.1.50:5000", "", true},
		{"direct LAN peer spoofs loopback XFF", "192.168.1.50:5000", "127.0.0.1", true},
		{"direct LAN peer spoofs ::1 XFF", "192.168.1.50:5000", "::1", true},
		{"local service with loopback XFF", "127.0.0.1:5000", "127.0.0.1", false},
		{"local service without XFF", "127.0.0.1:5000", "", false},
		{"local service over IPv6", "[::1]:5000", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, V2APIPath+"/no-such-route", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.xff != "" {
				req.Header.Set("X-Forwarded-For", tt.xff)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if got := rec.Code == http.StatusUnauthorized; got != tt.wantAuth {
				t.Fatalf("status %d, JWT enforced = %v, want %v", rec.Code, got, tt.wantAuth)
			}

			if tt.wantAuth && strings.TrimSpace(rec.Body.String()) != `{"message":"Unauthorized"}` {
				t.Fatalf("unexpected 401 body: %s", rec.Body.String())
			}
		})
	}
}

// v1 has no loopback skipper: a token is always required, whoever the peer is.
func TestV1RequiresTokenEvenFromLoopback(t *testing.T) {
	router := InitV1Router()

	for _, remote := range []string{"127.0.0.1:5000", "192.168.1.50:5000"} {
		req := httptest.NewRequest(http.MethodGet, "/v1/disks", nil)
		req.RemoteAddr = remote
		req.Header.Set("X-Forwarded-For", "127.0.0.1")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status %d, want 401", remote, rec.Code)
		}
	}
}
