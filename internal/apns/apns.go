// Package apns implements a minimal Apple Push Notification service sender
// using HTTP/2 and an ES256-signed provider JWT. No third-party dependencies
// — just crypto/ecdsa, encoding/pem, and net/http (which negotiates HTTP/2
// automatically over TLS for api.push.apple.com).
//
// Reference: https://developer.apple.com/documentation/usernotifications/sending_notification_requests_to_apns
package apns

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Environment selects which APNs endpoint to post to. Keep the .p8 the same;
// Apple accepts the same provider key at both endpoints.
type Environment string

const (
	EnvSandbox    Environment = "sandbox"
	EnvProduction Environment = "production"

	hostSandbox    = "api.sandbox.push.apple.com"
	hostProduction = "api.push.apple.com"
)

// APSPayload is the aps body; any extra top-level fields should travel
// alongside the `aps` object on the wire — see Send. The server-side tap
// handler reads Extra for target_ts so the iOS app can jump straight to a
// specific forecast hour.
type APSPayload struct {
	Title string
	Body  string
	Sound string         // default "default"
	Extra map[string]any // merged alongside "aps" at the top level
}

// Sender is the per-process APNs client. Safe for concurrent use.
type Sender struct {
	bundleID string
	env      Environment
	token    *providerToken
	http     *http.Client
	now      func() time.Time
}

// NewSenderFromP8 loads an APNs auth key (.p8) from disk and returns a Sender
// ready to dispatch. The team, key, and bundle IDs come from the Apple Developer
// portal — teamID identifies your account, keyID the specific .p8, bundleID the
// target iOS app. All three must match or APNs rejects with InvalidProviderToken /
// TopicDisallowed.
func NewSenderFromP8(path, teamID, keyID, bundleID string, env Environment) (*Sender, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("apns: read key: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("apns: .p8 is not PEM-encoded")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("apns: parse key: %w", err)
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("apns: .p8 is not an ECDSA key (got %T)", parsed)
	}
	return &Sender{
		bundleID: bundleID,
		env:      env,
		token:    newProviderToken(teamID, keyID, key),
		http:     &http.Client{Timeout: 30 * time.Second},
		now:      time.Now,
	}, nil
}

// Host returns the APNs hostname the sender will target. Useful in tests that
// want to redirect the client at a local httptest server.
func (s *Sender) Host() string {
	if s.env == EnvProduction {
		return hostProduction
	}
	return hostSandbox
}

// Send delivers one payload to one device token. Returns a Response describing
// what APNs said. A non-nil error means the network/HTTP layer failed; an error
// reported in Response.Reason means the request reached Apple and was refused.
func (s *Sender) Send(ctx context.Context, deviceToken string, p APSPayload) (*Response, error) {
	body, err := buildBody(p)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, "https://"+s.Host()+"/3/device/"+deviceToken, body)
}

// send is the wire-level layer; split out so tests can inject an alternate URL
// pointing at an httptest server.
func (s *Sender) send(ctx context.Context, url string, body []byte) (*Response, error) {
	jwt, err := s.token.get(s.now())
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apns-topic", s.bundleID)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "5")
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("content-type", "application/json")
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	out := &Response{Status: resp.StatusCode, APNsID: resp.Header.Get("apns-id")}
	if resp.StatusCode >= 400 && len(respBody) > 0 {
		var e errBody
		_ = json.Unmarshal(respBody, &e)
		out.Reason = e.Reason
	}
	return out, nil
}

// Response is the parsed APNs reply. Status 200 = delivered to Apple. Status
// 410 with Reason="Unregistered" and status 400 with Reason="BadDeviceToken"
// mean the caller should delete the device row (app uninstalled or token rotated).
type Response struct {
	Status int
	Reason string
	APNsID string
}

// ShouldRemoveToken returns true when APNs is telling us this token will never
// work again. Callers use this to prune push_devices on permanent failures.
func (r *Response) ShouldRemoveToken() bool {
	if r == nil {
		return false
	}
	return (r.Status == 410 && r.Reason == "Unregistered") ||
		(r.Status == 400 && (r.Reason == "BadDeviceToken" || r.Reason == "DeviceTokenNotForTopic"))
}

// OK reports whether APNs accepted the push.
func (r *Response) OK() bool { return r != nil && r.Status == http.StatusOK }

func buildBody(p APSPayload) ([]byte, error) {
	sound := p.Sound
	if sound == "" {
		sound = "default"
	}
	out := map[string]any{
		"aps": map[string]any{
			"alert": map[string]any{"title": p.Title, "body": p.Body},
			"sound": sound,
		},
	}
	for k, v := range p.Extra {
		if k == "aps" {
			continue
		}
		out[k] = v
	}
	return json.Marshal(out)
}

type errBody struct {
	Reason string `json:"reason"`
}
