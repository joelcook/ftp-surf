package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/api"
	"github.com/joeltcook93/ftp-surf/internal/apns"
	"github.com/joeltcook93/ftp-surf/internal/clock"
	"github.com/joeltcook93/ftp-surf/internal/forecast"
	"github.com/joeltcook93/ftp-surf/internal/ingest"
	"github.com/joeltcook93/ftp-surf/internal/push"
	"github.com/joeltcook93/ftp-surf/internal/scoring"
	"github.com/joeltcook93/ftp-surf/internal/store"
	"github.com/joeltcook93/ftp-surf/internal/web"
)

func main() {
	dbPath := flag.String("db", "./dev.db", "sqlite path")
	addr := flag.String("addr", ":8080", "http listen addr (unused for now)")
	ingestInterval := flag.Duration("ingest-interval", 15*time.Minute, "how often to run the ingest cycle")
	ingestOnce := flag.Bool("ingest-now", false, "run a single ingest cycle and exit")
	forecastOnce := flag.Bool("forecast-now", false, "compute and print a forecast, then exit")
	surflineSpot := flag.String("surfline-spot", os.Getenv("SURFLINE_SPOT"), "Surfline spotId (e.g. 5842041f4e65fad6a7708aa3)")
	surflineToken := flag.String("surfline-token", os.Getenv("SURFLINE_TOKEN"), "Surfline accesstoken")
	ehydroDistrict := flag.String("ehydro-district", "CESAJ", "USACE district code for eHydro surveys")
	ehydroFeature := flag.String("ehydro-feature", "%FORT PIERCE%", "SQL LIKE pattern for sdsfeaturename")
	ehydroInterval := flag.Duration("ehydro-interval", 24*time.Hour, "how often to poll eHydro (surveys published weekly at most)")
	apnsTeamID := flag.String("apns-team-id", os.Getenv("APNS_TEAM_ID"), "Apple Developer Team ID (required for push)")
	apnsKeyID := flag.String("apns-key-id", os.Getenv("APNS_KEY_ID"), "APNs auth key ID (required for push)")
	apnsKeyPath := flag.String("apns-key-path", os.Getenv("APNS_KEY_PATH"), "path to APNs .p8 (required for push)")
	apnsBundleID := flag.String("apns-bundle-id", os.Getenv("APNS_BUNDLE_ID"), "iOS app bundle ID, e.g. com.joeltcook93.ftpsurf")
	apnsEnv := flag.String("apns-env", "sandbox", "APNs environment: sandbox|production")
	pushInterval := flag.Duration("push-interval", 1*time.Hour, "how often to run the notification scheduler")
	pushNow := flag.Bool("push-now", false, "run one scheduler tick and exit")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := db.SeedCoefficients(ctx, scoring.DefaultV1()); err != nil {
		log.Fatalf("seed coefficients: %v", err)
	}
	if upgraded, err := db.UpgradeHandCoefficients(ctx, scoring.DefaultV1()); err != nil {
		log.Fatalf("upgrade coefficients: %v", err)
	} else if upgraded {
		log.Printf("coefficients: upgraded active set to %s", scoring.DefaultV1().Version)
	}

	ingestCfg := ingest.Config{
		BuoyStation:       "41114",
		TideStation:       "8722670",
		TideDatum:         "MLLW",
		WindLat:           27.4792,
		WindLon:           -80.2878,
		MarineLat:         27.5417,
		MarineLon:         -80.2083,
		SurflineSpot:      *surflineSpot,
		SurflineToken:     *surflineToken,
		EHydroDistrict:    *ehydroDistrict,
		EHydroFeatureLike: *ehydroFeature,
		NWSLat:            27.4792,
		NWSLon:            -80.2878,
	}
	forecastCfg := forecast.Config{
		BuoyStation: ingestCfg.BuoyStation,
		BarState:    scoring.BarUnknown,
	}
	orch := ingest.New(db, ingestCfg)

	pushSched := initPushScheduler(db, *apnsTeamID, *apnsKeyID, *apnsKeyPath, *apnsBundleID, *apnsEnv)

	if *pushNow {
		if pushSched == nil {
			log.Fatalf("push: cannot run -push-now, APNs not configured")
		}
		res, err := pushSched.Run(ctx)
		if err != nil {
			log.Fatalf("push: run: %v", err)
		}
		log.Printf("push: decision=%s score=%d target=%s delivered=%d/%d removed=%d",
			res.Decision, res.Score, res.TargetTs.Format(time.RFC3339),
			res.DevicesOK, res.DevicesAttempted, res.DevicesRemoved)
		return
	}

	if *ingestOnce {
		if err := orch.RunCycle(ctx); err != nil {
			log.Fatalf("ingest cycle: %v", err)
		}
		if err := orch.RunEHydroCycle(ctx); err != nil {
			log.Printf("ehydro cycle: %v", err)
		}
		printCounts(ctx, db)
		return
	}

	if *forecastOnce {
		series, err := forecast.Build(ctx, db, forecastCfg)
		if err != nil {
			log.Fatalf("forecast build: %v", err)
		}
		printForecast(series)
		return
	}

	go func() {
		log.Println("ingest: running initial cycle")
		if err := orch.RunCycle(ctx); err != nil {
			log.Printf("initial ingest: %v", err)
		}
		if _, err := forecast.Build(ctx, db, forecastCfg); err != nil {
			log.Printf("initial forecast: %v", err)
		}
		printCounts(ctx, db)

		t := time.NewTicker(*ingestInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := orch.RunCycle(ctx); err != nil {
					log.Printf("ingest cycle: %v", err)
					continue
				}
				if _, err := forecast.Build(ctx, db, forecastCfg); err != nil {
					log.Printf("forecast build: %v", err)
				}
			}
		}
	}()

	// Push scheduler goroutine: hourly bandit tick + expired-opportunity sweep.
	// Off entirely when APNs isn't configured; initPushScheduler returned nil.
	if pushSched != nil {
		go runPushLoop(ctx, pushSched, *pushInterval)
	}

	// Separate, slower ticker for eHydro — surveys publish weekly at most.
	go func() {
		if err := orch.RunEHydroCycle(ctx); err != nil {
			log.Printf("initial ehydro: %v", err)
		}
		t := time.NewTicker(*ehydroInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := orch.RunEHydroCycle(ctx); err != nil {
					log.Printf("ehydro cycle: %v", err)
				}
			}
		}
	}()

	srv, err := web.New(db, forecastCfg, *surflineSpot)
	if err != nil {
		log.Fatalf("web: %v", err)
	}
	srv.Push = pushSched

	apiSrv := api.New(db, forecastCfg)

	// Mux the HTML UI and the JSON API at the root: /api/* goes to the api
	// package, everything else to the web templates.
	mux := http.NewServeMux()
	mux.Handle("/api/", apiSrv.Handler())
	mux.Handle("/", srv.Handler())

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Printf("http: listening on %s", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()

	log.Printf("ftp-surf: db=%s ingest-interval=%s addr=%s", *dbPath, *ingestInterval, *addr)
	<-ctx.Done()
	log.Println("shutting down")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
}

func initPushScheduler(db *store.DB, teamID, keyID, keyPath, bundleID, env string) *push.Scheduler {
	if teamID == "" || keyID == "" || keyPath == "" || bundleID == "" {
		log.Printf("push: disabled (set -apns-team-id, -apns-key-id, -apns-key-path, -apns-bundle-id to enable)")
		return nil
	}
	apnsEnv := apns.EnvSandbox
	if env == "production" {
		apnsEnv = apns.EnvProduction
	}
	sender, err := apns.NewSenderFromP8(keyPath, teamID, keyID, bundleID, apnsEnv)
	if err != nil {
		log.Printf("push: disabled (apns init failed): %v", err)
		return nil
	}
	log.Printf("push: enabled bundle=%s env=%s", bundleID, apnsEnv)
	return push.New(db, push.APNsSender{S: sender})
}

// runPushLoop drives the bandit scheduler. First tick is delayed 5 min so the
// initial forecast build has time to populate forecast_hourly. The sweep runs
// on the same ticker because both touch the same tables and sharing the tick
// keeps the goroutine bookkeeping minimal.
func runPushLoop(ctx context.Context, sched *push.Scheduler, interval time.Duration) {
	warmup := time.NewTimer(5 * time.Minute)
	select {
	case <-ctx.Done():
		warmup.Stop()
		return
	case <-warmup.C:
	}
	tick := func() {
		res, err := sched.Run(ctx)
		if err != nil {
			log.Printf("push: scheduler: %v", err)
		} else {
			log.Printf("push: decision=%s score=%d target=%s delivered=%d/%d",
				res.Decision, res.Score, res.TargetTs.Format(time.RFC3339),
				res.DevicesOK, res.DevicesAttempted)
		}
		if n, err := push.SweepExpired(ctx, sched.DB, time.Now().UTC()); err != nil {
			log.Printf("push: sweep: %v", err)
		} else if n > 0 {
			log.Printf("push: sweep applied fatigue penalty to %d event(s)", n)
		}
	}
	tick()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			tick()
		}
	}
}

func printForecast(series forecast.Series) {
	fmt.Printf("forecast computed at %s with coeffs %s (%d hours)\n",
		series.ComputedAt.Format(time.RFC3339), series.CoeffsVersion, len(series.Hours))
	fmt.Printf("%-18s  %-3s  %-3s  %-4s  %-4s  %-4s  %-4s  %-5s  %-7s\n",
		"local time", "scr", "gen", "wKt", "wDir", "tFt", "sH", "sP", "label")
	for i, h := range series.Hours {
		if i%3 != 0 {
			continue
		}
		local := clock.Local(h.Ts)
		fmt.Printf("%-18s  %3d  %3d  %4.1f  %4.0f  %4.1f  %4.1f  %5.1f  %-7s\n",
			local.Format("Mon 01/02 15:04"),
			h.Score, h.Generic,
			h.WindKt, h.WindDir, h.TideFt,
			h.SwellHFt, h.SwellPS,
			scoring.Label(h.Score))
	}
}

func printCounts(ctx context.Context, db *store.DB) {
	obs, _ := db.CountBuoyObs(ctx)
	tide, _ := db.CountTidePredictions(ctx)
	wind, _ := db.CountWindForecast(ctx)
	marine, _ := db.CountMarineForecast(ctx)
	fmt.Printf("counts: obs_buoy=%d tide_predictions=%d wind_forecast=%d marine_forecast=%d\n",
		obs, tide, wind, marine)
	health, err := db.ListIngestHealth(ctx)
	if err != nil {
		log.Printf("health list: %v", err)
		return
	}
	for _, h := range health {
		last := "never"
		if !h.LastOkAt.IsZero() {
			last = h.LastOkAt.Format(time.RFC3339)
		}
		errStr := ""
		if h.LastError.Valid {
			errStr = " err=" + h.LastError.String
		}
		fmt.Printf("  health: %s last_ok=%s%s\n", h.Source, last, errStr)
	}
}
