package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/example/mindergas/internal/db"
	"github.com/example/mindergas/internal/export"
	"github.com/example/mindergas/pkg/models"
)

// missingReadings returns the readings whose day is not in existing, with
// their timestamps normalized to midnight in loc.
func missingReadings(readings []db.Reading, existing map[string]bool, loc *time.Location) []db.Reading {
	var missing []db.Reading
	for _, r := range readings {
		y, m, d := r.Timestamp.In(loc).Date()
		midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
		if !existing[export.Day(midnight)] {
			missing = append(missing, db.Reading{Timestamp: midnight, TotalGasM3: r.TotalGasM3})
		}
	}
	return missing
}

// postMissing uploads the readings one by one and records each success in the
// export file. A rejected reading is logged and skipped; the returned error
// then reports how many failed.
func postMissing(ctx context.Context, logger *log.Logger, missing []db.Reading, exportPath string, dryRun bool,
	delay time.Duration, post func(context.Context, []byte) error) error {
	failed := 0
	for i, r := range missing {
		payload := models.MeterReading{
			Date:    r.Timestamp.Format("2006-01-02T15:04:05"),
			Reading: r.TotalGasM3,
		}
		b, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}
		logger.Printf("[%d/%d] date=%s reading=%v", i+1, len(missing), payload.Date, payload.Reading)

		if dryRun {
			fmt.Println(string(b))
			continue
		}
		if i > 0 {
			time.Sleep(delay)
		}
		if err := post(ctx, b); err != nil {
			logger.Printf("post failed for %s: %v", payload.Date, err)
			failed++
			continue
		}
		if err := export.Append(exportPath, r.Timestamp, r.TotalGasM3); err != nil {
			return fmt.Errorf("%s was uploaded but could not be recorded in %s: %w", payload.Date, exportPath, err)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d readings failed", failed, len(missing))
	}
	return nil
}
