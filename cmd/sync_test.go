package main

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/example/mindergas/internal/db"
	"github.com/example/mindergas/internal/export"
)

func TestMissingReadings(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		t.Fatal(err)
	}
	readings := []db.Reading{
		{Timestamp: time.Date(2025, 6, 1, 22, 0, 0, 0, time.UTC), TotalGasM3: 1},  // 2 June, summer time
		{Timestamp: time.Date(2025, 6, 2, 22, 0, 5, 0, time.UTC), TotalGasM3: 2},  // 3 June
		{Timestamp: time.Date(2025, 12, 1, 23, 0, 0, 0, time.UTC), TotalGasM3: 3}, // 2 December, winter time
	}
	got := missingReadings(readings, map[string]bool{"2025-06-02": true}, loc)
	if len(got) != 2 {
		t.Fatalf("got %d readings, want 2: %v", len(got), got)
	}
	for i, want := range []string{"2025-06-03 00:00:00", "2025-12-02 00:00:00"} {
		if s := got[i].Timestamp.Format("2006-01-02 15:04:05"); s != want {
			t.Errorf("reading %d: got %s, want %s", i, s, want)
		}
	}
}

func TestPostMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "export.csv")
	const base = "Datum/tijd;Meterstand\n2025-06-01 00:00:00;1,5\n"
	if err := os.WriteFile(path, []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	missing := []db.Reading{
		{Timestamp: time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC), TotalGasM3: 2.5},
		{Timestamp: time.Date(2025, 6, 3, 0, 0, 0, 0, time.UTC), TotalGasM3: 3.5},
		{Timestamp: time.Date(2025, 6, 4, 0, 0, 0, 0, time.UTC), TotalGasM3: 4.5},
	}
	logger := log.New(io.Discard, "", 0)
	calls := 0
	post := func(_ context.Context, b []byte) error {
		calls++
		if strings.Contains(string(b), "2025-06-03") {
			return errors.New("rejected")
		}
		return nil
	}

	if err := postMissing(context.Background(), logger, missing, path, true, 0, post); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); calls != 0 || string(got) != base {
		t.Fatalf("dry run posted %d times or changed the file: %q", calls, got)
	}

	if err := postMissing(context.Background(), logger, missing, path, false, 0, post); err == nil {
		t.Error("expected an error when a reading fails")
	}
	if calls != 3 {
		t.Errorf("got %d posts, want 3", calls)
	}
	days, err := export.ReadDays(path)
	if err != nil {
		t.Fatal(err)
	}
	if !days["2025-06-02"] || days["2025-06-03"] || !days["2025-06-04"] {
		t.Errorf("only successful uploads should be recorded, got %v", days)
	}
}
