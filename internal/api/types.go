package api

import "time"

// Hour is the wire shape for a single forecast hour. All the fields the iOS
// client needs to render a score card or a factor drawer, flattened so the
// client doesn't need to know about store.ForecastHour's internal layout.
type Hour struct {
	Ts            time.Time `json:"ts"`
	ComputedAt    time.Time `json:"computed_at"`
	CoeffsVersion string    `json:"coeffs_version"`
	Score         int       `json:"score"`
	Generic       int       `json:"generic"`
	Label         string    `json:"label"`

	// Factor multipliers (~0.0..~1.2), suitable for the drawer's tone bars.
	Base   float64 `json:"base"`
	Jetty  float64 `json:"jetty"`
	Tide   float64 `json:"tide"`
	Wind   float64 `json:"wind"`
	Shadow float64 `json:"shadow"`
	Bar    float64 `json:"bar"`

	// Raw inputs — the numbers the score came from.
	WindKt      float64 `json:"wind_kt"`
	WindDir     float64 `json:"wind_dir"`
	TideFt      float64 `json:"tide_ft"`
	SwellHFt    float64 `json:"swell_h_ft"`
	SwellPS     float64 `json:"swell_p_s"`
	SwellDirDeg float64 `json:"swell_dir_deg"`

	Reasoning []string `json:"reasoning,omitempty"`

	// Local-knowledge overlays — derived from Ts, not the physical model.
	// ParkAccess: "pass" (pre-8AM, pass-holders only) | "open".
	ParkAccess string `json:"park_access"`

	// LightningRisk: "" | "watch" | "warning" — populated when an active
	// NWS alert's window overlaps this hour. Warning wins over watch.
	LightningRisk  string `json:"lightning_risk,omitempty"`
	LightningEvent string `json:"lightning_event,omitempty"`
}

type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Hours int       `json:"hours"`
	Peak  int       `json:"peak"`
	Avg   int       `json:"avg"`
}

type SourceHealthJSON struct {
	Source   string     `json:"source"`
	LastOkAt *time.Time `json:"last_ok_at,omitempty"`
	AgeMin   int        `json:"age_min"`
	Fresh    bool       `json:"fresh"`
	LastErr  string     `json:"last_error,omitempty"`
}

type BarState struct {
	Kind       string    `json:"kind"`
	Source     string    `json:"source"`
	ObservedAt time.Time `json:"observed_at"`
	Reason     string    `json:"reason,omitempty"`
}
