// Package export reads and extends the meter readings CSV that can be
// exported from mindergas.nl ("Datum/tijd;Meterstand", decimal commas).
package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	dayLayout  = "2006-01-02"
	timeLayout = "2006-01-02 15:04:05"
)

// Day returns the key used to compare readings: the calendar date of t in its
// own location.
func Day(t time.Time) string { return t.Format(dayLayout) }

// ReadDays returns the set of days that have a reading in the export. Any
// malformed row is an error: skipping it would make its day look missing and
// cause a duplicate upload.
func ReadDays(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = ';'
	r.FieldsPerRecord = 2

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if strings.TrimPrefix(header[0], "\ufeff") != "Datum/tijd" || header[1] != "Meterstand" {
		return nil, fmt.Errorf("unexpected header %q, want Datum/tijd;Meterstand", header)
	}

	days := make(map[string]bool)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := r.FieldPos(0)
		ts, err := time.Parse(timeLayout, rec[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if _, err := strconv.ParseFloat(strings.Replace(rec[1], ",", ".", 1), 64); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		days[Day(ts)] = true
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("no readings found in %s", path)
	}
	return days, nil
}

// Append records an uploaded reading in the export file, so that a later run
// does not upload it again.
func Append(path string, t time.Time, value float64) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	defer f.Close()

	line := fmt.Sprintf("%s;%s\n", t.Format(timeLayout),
		strings.Replace(strconv.FormatFloat(value, 'f', -1, 64), ".", ",", 1))

	// The export may not end in a newline.
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			line = "\n" + line
		}
	}
	_, err = f.WriteString(line)
	return err
}
