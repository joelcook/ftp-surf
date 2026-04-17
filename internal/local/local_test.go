package local

import (
	"testing"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
)

// at builds a time at the given local (Eastern) weekday and hour. Uses a
// fixed anchor week (2026-04-13 is a Monday) so weekday math is stable.
func at(wd time.Weekday, hour int) time.Time {
	base := time.Date(2026, 4, 13, 0, 0, 0, 0, clock.Eastern())
	offset := (int(wd) - int(time.Monday) + 7) % 7
	return base.AddDate(0, 0, offset).Add(time.Duration(hour) * time.Hour)
}

func TestParkAccess(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
		want string
	}{
		{"midnight", at(time.Tuesday, 0), "pass"},
		{"5AM dawn patrol", at(time.Tuesday, 5), "pass"},
		{"7:59AM", at(time.Tuesday, 7), "pass"},
		{"8AM gate opens", at(time.Tuesday, 8), "open"},
		{"noon", at(time.Tuesday, 12), "open"},
		{"8PM", at(time.Saturday, 20), "open"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParkAccess(tc.t)
			if got != tc.want {
				t.Fatalf("ParkAccess(%s) = %q, want %q", tc.t, got, tc.want)
			}
		})
	}
}

// UTC inputs must produce the same result as Eastern — verifies the
// internal TZ conversion.
func TestParkAccess_UTCInputRespectsEastern(t *testing.T) {
	utc := time.Date(2026, 7, 15, 11, 0, 0, 0, time.UTC) // Wed 07:00 EDT
	if got := ParkAccess(utc); got != "pass" {
		t.Fatalf("ParkAccess(UTC 7AM Wed) = %q, want pass", got)
	}
}
