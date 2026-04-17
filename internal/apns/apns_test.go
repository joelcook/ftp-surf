package apns

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSenderSendsSignedAndShapedRequest(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("genkey: %v", err)
	}
	const (
		teamID   = "TEAM12345X"
		keyID    = "KEYID12345"
		bundleID = "com.joeltcook93.ftpsurf"
	)

	var gotReq *http.Request
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("apns-id", "test-apns-id")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := &Sender{
		bundleID: bundleID,
		env:      EnvSandbox,
		token:    newProviderToken(teamID, keyID, key),
		http:     srv.Client(),
		now:      func() time.Time { return time.Unix(1_700_000_000, 0) },
	}

	body, err := buildBody(APSPayload{
		Title: "Glass at FP",
		Body:  "+4ft E/NE 11s @ 7am — score 72",
		Extra: map[string]any{"target_ts": int64(1712934000)},
	})
	if err != nil {
		t.Fatalf("buildBody: %v", err)
	}
	resp, err := s.send(context.Background(), srv.URL+"/3/device/deadbeef", body)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !resp.OK() {
		t.Fatalf("want OK, got status=%d reason=%q", resp.Status, resp.Reason)
	}
	if resp.APNsID != "test-apns-id" {
		t.Errorf("apns-id: want test-apns-id, got %q", resp.APNsID)
	}

	if got := gotReq.Header.Get("apns-topic"); got != bundleID {
		t.Errorf("apns-topic: want %q, got %q", bundleID, got)
	}
	if got := gotReq.Header.Get("apns-push-type"); got != "alert" {
		t.Errorf("apns-push-type: want alert, got %q", got)
	}
	if got := gotReq.Header.Get("apns-priority"); got != "5" {
		t.Errorf("apns-priority: want 5, got %q", got)
	}

	auth := gotReq.Header.Get("authorization")
	if !strings.HasPrefix(auth, "bearer ") {
		t.Fatalf("authorization: want 'bearer ...', got %q", auth)
	}
	jwt := strings.TrimPrefix(auth, "bearer ")
	verifyJWT(t, jwt, &key.PublicKey, teamID, keyID)

	var payload struct {
		APS struct {
			Alert struct{ Title, Body string }
			Sound string
		} `json:"aps"`
		TargetTs int64 `json:"target_ts"`
	}
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("decode body: %v\n%s", err, gotBody)
	}
	if payload.APS.Alert.Title != "Glass at FP" {
		t.Errorf("alert.title: want 'Glass at FP', got %q", payload.APS.Alert.Title)
	}
	if payload.APS.Sound != "default" {
		t.Errorf("sound: want default, got %q", payload.APS.Sound)
	}
	if payload.TargetTs != 1712934000 {
		t.Errorf("target_ts: want 1712934000, got %d", payload.TargetTs)
	}
}

func TestProviderTokenCachesUntilExpiry(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	p := newProviderToken("TEAM", "KID", key)
	t0 := time.Unix(1_700_000_000, 0)
	a, err := p.get(t0)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	b, _ := p.get(t0.Add(54 * time.Minute))
	if a != b {
		t.Errorf("token should still be cached at 54 min")
	}
	c, _ := p.get(t0.Add(56 * time.Minute))
	if a == c {
		t.Errorf("token should have rotated past 55 min")
	}
}

func TestShouldRemoveToken(t *testing.T) {
	cases := []struct {
		r    Response
		want bool
	}{
		{Response{Status: 200}, false},
		{Response{Status: 410, Reason: "Unregistered"}, true},
		{Response{Status: 400, Reason: "BadDeviceToken"}, true},
		{Response{Status: 400, Reason: "DeviceTokenNotForTopic"}, true},
		{Response{Status: 400, Reason: "PayloadTooLarge"}, false},
		{Response{Status: 503, Reason: "ServiceUnavailable"}, false},
	}
	for _, c := range cases {
		if got := c.r.ShouldRemoveToken(); got != c.want {
			t.Errorf("%+v: want %v, got %v", c.r, c.want, got)
		}
	}
}

func TestNewSenderFromP8(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	p8 := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	dir := t.TempDir()
	path := filepath.Join(dir, "AuthKey.p8")
	if err := os.WriteFile(path, p8, 0600); err != nil {
		t.Fatalf("write: %v", err)
	}
	s, err := NewSenderFromP8(path, "TEAM", "KID", "com.example", EnvSandbox)
	if err != nil {
		t.Fatalf("NewSenderFromP8: %v", err)
	}
	if s.Host() != hostSandbox {
		t.Errorf("host: want %s, got %s", hostSandbox, s.Host())
	}
}

// verifyJWT re-implements the minimal JWT check APNs does on its side: split
// into three segments, verify the ES256 signature against the provider key,
// decode the payload, and assert iss/kid/alg.
func verifyJWT(t *testing.T, jwt string, pub *ecdsa.PublicKey, teamID, keyID string) {
	t.Helper()
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt: want 3 segments, got %d", len(parts))
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode header: %v", err)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode sig: %v", err)
	}
	if len(sig) != 64 {
		t.Fatalf("sig: want 64 raw bytes (r||s P-256), got %d", len(sig))
	}
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(pub, sum[:], r, s) {
		t.Fatal("jwt signature did not verify against provider public key")
	}
	var header struct{ Alg, Kid, Typ string }
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		t.Fatalf("header json: %v", err)
	}
	if header.Alg != "ES256" || header.Kid != keyID {
		t.Errorf("header: want alg=ES256 kid=%s, got %+v", keyID, header)
	}
	var payload struct {
		Iss string `json:"iss"`
		Iat int64  `json:"iat"`
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		t.Fatalf("payload json: %v", err)
	}
	if payload.Iss != teamID {
		t.Errorf("iss: want %s, got %s", teamID, payload.Iss)
	}
	if payload.Iat == 0 {
		t.Error("iat: want nonzero")
	}
}
