// Command logsession inserts a single session row using reconstructed
// conditions at session_start. Used for backdated entries that fall outside
// the live forecast_hourly horizon (which only starts at the current hour).
//
// Inputs/factors/score are computed via forecast.SnapshotAt against the
// currently-active coefficient set and the latest ingested wind/marine/tide/
// buoy data. The row is the immutable calibration-ready record.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
)

func main() {
	dbPath := flag.String("db", "./dev.db", "sqlite path")
	startStr := flag.String("start", "", "session start, datetime-local in Eastern (e.g. 2026-04-17T08:00)")
	endStr := flag.String("end", "", "session end, optional, same format")
	rating := flag.Int("rating", -1, "session rating 0-100")
	peak := flag.String("peak", "first", "peak: first|second|third|ok_signs|other")
	bar := flag.String("bar", string(scoring.BarUnknown), "bar state")
	equipment := flag.String("equipment", "", "equipment note")
	notes := flag.String("notes", "", "session notes")
	buoy := flag.String("buoy", "41114", "buoy station used for snapshot fallback")
	flag.Parse()

	if *startStr == "" || *rating < 0 || *rating > 100 {
		flag.Usage()
		log.Fatalf("required: -start <datetime> -rating <0-100>")
	}

	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		log.Fatalf("load tz: %v", err)
	}
	start, err := time.ParseInLocation("2006-01-02T15:04", *startStr, loc)
	if err != nil {
		log.Fatalf("parse start: %v", err)
	}
	var endPtr *time.Time
	if *endStr != "" {
		end, err := time.ParseInLocation("2006-01-02T15:04", *endStr, loc)
		if err != nil {
			log.Fatalf("parse end: %v", err)
		}
		endUTC := end.UTC()
		endPtr = &endUTC
	}
	startUTC := start.UTC()

	ctx := context.Background()
	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	cfg := forecast.Config{BuoyStation: *buoy, BarState: scoring.BarKind(*bar)}
	in, score, err := forecast.SnapshotAt(ctx, db, cfg, startUTC)
	if err != nil {
		log.Fatalf("snapshot: %v", err)
	}

	fScore := score.Final
	gScore := score.Generic
	draft := store.SessionDraft{
		SessionStart:  startUTC,
		SessionEnd:    endPtr,
		Rating:        *rating,
		Peak:          *peak,
		Equipment:     *equipment,
		Notes:         *notes,
		BarState:      scoring.BarKind(*bar),
		ForecastScore: &fScore,
		GenericScore:  &gScore,
		CoeffsVersion: score.CoeffsVersion,
		Inputs:        in,
		Factors:       score.Factors,
	}
	id, err := db.InsertSession(ctx, draft)
	if err != nil {
		log.Fatalf("insert: %v", err)
	}

	hour := clock.FloorHour(startUTC)
	local := clock.Local(hour)
	fmt.Printf("session %d logged for %s (%s UTC)\n", id, local.Format("Mon 01/02 15:04 MST"), hour.Format(time.RFC3339))
	fmt.Printf("  coeffs:   %s\n", score.CoeffsVersion)
	fmt.Printf("  rating:   %d  (%s)\n", *rating, scoring.Label(*rating))
	fmt.Printf("  local:    %d  (%s)\n", score.Final, scoring.Label(score.Final))
	fmt.Printf("  generic:  %d  (%s)\n", score.Generic, scoring.Label(score.Generic))
	fmt.Printf("  delta:    %+d  (rating - local)\n", *rating-score.Final)
	fmt.Printf("  swell:    %.1fft @ %.1fs from %.0f°\n", in.PrimarySwellHFt, in.PrimarySwellPS, in.PrimarySwellDirDeg)
	fmt.Printf("  wind:     %.1fkt from %.0f°\n", in.WindSpeedKt, in.WindDirDeg)
	fmt.Printf("  tide:     %.2fft  trend=%s\n", in.TideFt, in.TideTrend)
	fmt.Printf("  factors:  base=%.2f jetty=%.2f tide=%.2f wind=%.2f shadow=%.2f bar=%.2f\n",
		score.Factors.Base, score.Factors.Jetty, score.Factors.Tide,
		score.Factors.Wind, score.Factors.Shadow, score.Factors.Bar)
}
