// Package local encodes non-physical rules specific to North Jetty — the
// things that don't fit in the scoring model but change whether a user
// should actually go. Currently: park access (pre-8AM is pass-holders only).
//
// Rules sourced from fp-knowledge/12-local-knowledge.md. Pure functions of
// the timestamp — no external data, safe to call from any handler.
package local

import (
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
)

// ParkAccess returns "pass" when the state park's public gate isn't open
// yet (pre-8AM local) so only annual-pass holders with the monthly combo
// can reach the parking lot; otherwise "open". Park closes at sundown, but
// sundown varies by season; we flag the hard rule (pre-8AM) and let the
// user judge dusk themselves.
func ParkAccess(t time.Time) string {
	if t.In(clock.Eastern()).Hour() < 8 {
		return "pass"
	}
	return "open"
}
