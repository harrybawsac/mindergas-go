package export

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "export.csv")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadDays(t *testing.T) {
	p := write(t, "\ufeffDatum/tijd;Meterstand\n2025-06-02 00:00:00;3488,524\n2025-06-04 00:00:00;3490\n")
	days, err := ReadDays(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || !days["2025-06-02"] || !days["2025-06-04"] {
		t.Errorf("unexpected days: %v", days)
	}
}

func TestReadDays_Rejects(t *testing.T) {
	for name, content := range map[string]string{
		"empty":        "",
		"wrong format": "timestamp,value\n2025-06-02T00:00:00,1.5\n",
		"no rows":      "Datum/tijd;Meterstand\n",
		"bad date":     "Datum/tijd;Meterstand\n02-06-2025;1,5\n",
		"bad value":    "Datum/tijd;Meterstand\n2025-06-02 00:00:00;abc\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ReadDays(write(t, content)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestAppend(t *testing.T) {
	const base = "Datum/tijd;Meterstand\n2025-06-02 00:00:00;3488,524"
	const want = base + "\n2025-06-03 00:00:00;3489,17\n"
	for name, content := range map[string]string{"newline": base + "\n", "no newline": base} {
		t.Run(name, func(t *testing.T) {
			p := write(t, content)
			if err := Append(p, time.Date(2025, 6, 3, 0, 0, 0, 0, time.UTC), 3489.17); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(p)
			if string(got) != want {
				t.Errorf("got %q, want %q", got, want)
			}
			if days, err := ReadDays(p); err != nil || !days["2025-06-03"] {
				t.Errorf("appended day not read back: %v %v", days, err)
			}
		})
	}
}
