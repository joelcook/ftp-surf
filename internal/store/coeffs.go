package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/joeltcook93/ftp-surf/internal/scoring"
)

// SeedCoefficients inserts the given coefficient set if no active set exists yet.
// It is idempotent: subsequent calls are no-ops when an active row is present.
func (db *DB) SeedCoefficients(ctx context.Context, c scoring.CoeffSet) error {
	var version string
	err := db.Read.QueryRowContext(ctx, `SELECT version FROM coeff_sets WHERE active = 1 LIMIT 1`).Scan(&version)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("seed check: %w", err)
	}
	js, err := c.JSON()
	if err != nil {
		return err
	}
	_, err = db.Write.ExecContext(ctx, `
INSERT INTO coeff_sets (version, created_at, active, json) VALUES (?, ?, 1, ?)
ON CONFLICT(version) DO UPDATE SET active = 1
`, c.Version, time.Now().Unix(), js)
	return err
}

// UpgradeHandCoefficients swaps the active set to c when the active version
// differs from c.Version. No-op when versions match. Intended for code-driven
// hand-tuned bumps; Python calibration should write directly to coeff_sets
// with its own version string and flip active independently.
func (db *DB) UpgradeHandCoefficients(ctx context.Context, c scoring.CoeffSet) (bool, error) {
	var current string
	err := db.Read.QueryRowContext(ctx, `SELECT version FROM coeff_sets WHERE active = 1 LIMIT 1`).Scan(&current)
	if err == sql.ErrNoRows {
		return false, db.SeedCoefficients(ctx, c)
	}
	if err != nil {
		return false, fmt.Errorf("upgrade check: %w", err)
	}
	if current == c.Version {
		return false, nil
	}
	js, err := c.JSON()
	if err != nil {
		return false, err
	}
	tx, err := db.Write.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE coeff_sets SET active = 0 WHERE active = 1`); err != nil {
		tx.Rollback()
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO coeff_sets (version, created_at, active, json) VALUES (?, ?, 1, ?)
ON CONFLICT(version) DO UPDATE SET active = 1, json = excluded.json
`, c.Version, time.Now().Unix(), js); err != nil {
		tx.Rollback()
		return false, err
	}
	return true, tx.Commit()
}

// ActiveCoefficients returns the coefficient set marked active=1.
func (db *DB) ActiveCoefficients(ctx context.Context) (scoring.CoeffSet, error) {
	var js string
	err := db.Read.QueryRowContext(ctx, `SELECT json FROM coeff_sets WHERE active = 1 LIMIT 1`).Scan(&js)
	if err != nil {
		return scoring.CoeffSet{}, err
	}
	return scoring.CoeffsFromJSON(js)
}
