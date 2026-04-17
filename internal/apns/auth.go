package apns

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// providerToken mints and caches APNs provider JWTs. Apple says tokens are
// valid up to 1 hour; we refresh at 55 minutes so a near-boundary request
// can't race the expiry. Thread-safe — one sender can fan out to many goroutines.
type providerToken struct {
	teamID string
	keyID  string
	key    *ecdsa.PrivateKey

	mu      sync.Mutex
	cached  string
	expires time.Time
}

func newProviderToken(teamID, keyID string, key *ecdsa.PrivateKey) *providerToken {
	return &providerToken{teamID: teamID, keyID: keyID, key: key}
}

// get returns a current JWT, minting a fresh one if the cache is stale.
func (p *providerToken) get(now time.Time) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cached != "" && now.Before(p.expires) {
		return p.cached, nil
	}
	header := encodeSegment(map[string]string{"alg": "ES256", "kid": p.keyID, "typ": "JWT"})
	payload := encodeSegment(map[string]any{"iss": p.teamID, "iat": now.Unix()})
	signingInput := header + "." + payload
	sum := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, p.key, sum[:])
	if err != nil {
		return "", fmt.Errorf("apns: sign jwt: %w", err)
	}
	// APNs expects raw r||s, left-padded to the curve byte size — not DER.
	curveBytes := (p.key.Curve.Params().BitSize + 7) / 8
	sig := make([]byte, 2*curveBytes)
	padBigInt(sig[:curveBytes], r)
	padBigInt(sig[curveBytes:], s)
	token := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
	p.cached = token
	p.expires = now.Add(55 * time.Minute)
	return token, nil
}

func encodeSegment(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func padBigInt(dst []byte, n *big.Int) {
	b := n.Bytes()
	copy(dst[len(dst)-len(b):], b)
}
