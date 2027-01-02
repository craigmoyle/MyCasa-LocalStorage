package route

import (
	"crypto/ecdsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/IceWhaleTech/CasaOS-Common/utils/jwt"
)

// Only access tokens (issuer "casaos") open the API: a refresh token is signed by the same key but is not one.
func TestOnlyAccessTokensAccepted(t *testing.T) {
	priv, pub, err := jwt.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	prev := getPublicKey
	getPublicKey = func() (*ecdsa.PublicKey, error) { return pub, nil }
	t.Cleanup(func() { getPublicKey = prev })

	token := func(issuer string) string {
		tok, err := jwt.GenerateToken("u", priv, 1, issuer, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	for name, r := range map[string]struct {
		router http.Handler
		path   string
		query  bool // ?token= accepted
	}{
		"v1": {InitV1Router(), "/v1/disks", true},
		"v2": {InitV2Router(), V2APIPath + "/no-such-route", false},
	} {
		for issuer, want := range map[string]bool{"casaos": true, "refresh": false, "evil": false} {
			for _, viaQuery := range []bool{false, true} {
				if viaQuery && !r.query {
					continue
				}
				req := httptest.NewRequest(http.MethodGet, r.path, nil)
				req.RemoteAddr = "192.168.1.50:5000"
				if viaQuery {
					req.URL.RawQuery = "token=" + token(issuer)
				} else {
					req.Header.Set("Authorization", token(issuer))
				}
				rec := httptest.NewRecorder()
				r.router.ServeHTTP(rec, req)
				// past the check, the handler may fail (no services here): anything but 401
				if got := rec.Code != http.StatusUnauthorized; got != want {
					t.Errorf("%s %s token (query=%v): status %d, accepted=%v want %v", name, issuer, viaQuery, rec.Code, got, want)
				}
			}
		}
	}
}
