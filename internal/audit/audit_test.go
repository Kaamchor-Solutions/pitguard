package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeCSV(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "features.csv")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunPassesPointInTimeRows(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at,available_at\n2026-10-17T10:00:00Z,2026-10-17T09:45:00Z,2026-10-17T09:25:00Z\n")
	report, err := Run(path, Options{
		PredictionTimeColumn:    "prediction_at",
		EventTimeColumns:        []string{"event_at"},
		AvailabilityTimeColumns: []string{"available_at"},
		SourceDelay:             30 * time.Minute,
		MaxAge:                  24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Passed() || report.RowsScanned != 1 {
		t.Fatalf("expected one passing row, got %+v", report)
	}
}

func TestRunFindsFutureAndLateAvailability(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at,available_at\n2026-10-17T10:00:00Z,2026-10-17T10:01:00Z,2026-10-17T09:40:00Z\n")
	report, err := Run(path, Options{
		PredictionTimeColumn:    "prediction_at",
		EventTimeColumns:        []string{"event_at"},
		AvailabilityTimeColumns: []string{"available_at"},
		SourceDelay:             30 * time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.IssuesCount != 2 {
		t.Fatalf("expected two violations, got %+v", report)
	}
	if report.Issues[0].Rule != "future_event_time" || report.Issues[1].Rule != "late_availability" {
		t.Fatalf("unexpected violations: %+v", report.Issues)
	}
}

func TestRunFindsStaleAndMissingTimestamps(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at,available_at\n2026-10-17T10:00:00Z,2026-10-01T10:00:00Z,\n")
	report, err := Run(path, Options{
		PredictionTimeColumn:    "prediction_at",
		EventTimeColumns:        []string{"event_at"},
		AvailabilityTimeColumns: []string{"available_at"},
		MaxAge:                  24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.IssuesCount != 2 {
		t.Fatalf("expected stale and missing-time issues, got %+v", report)
	}
}

func TestRunCapsIssueExamples(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at\n2026-10-17T10:00:00Z,2026-10-17T11:00:00Z\n2026-10-17T10:00:00Z,2026-10-17T11:00:00Z\n")
	report, err := Run(path, Options{PredictionTimeColumn: "prediction_at", EventTimeColumns: []string{"event_at"}, MaxIssues: 1})
	if err != nil {
		t.Fatal(err)
	}
	if report.IssuesCount != 2 || len(report.Issues) != 1 || !report.IssuesTruncated {
		t.Fatalf("expected capped report with two total issues, got %+v", report)
	}
}

func TestRunRejectsUnknownColumnAndRaggedRow(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at\n2026-10-17T10:00:00Z,2026-10-17T09:00:00Z,extra\n")
	_, err := Run(path, Options{PredictionTimeColumn: "missing", EventTimeColumns: []string{"event_at"}})
	if err == nil || !strings.Contains(err.Error(), `column "missing"`) {
		t.Fatalf("expected missing column error, got %v", err)
	}
	_, err = Run(path, Options{PredictionTimeColumn: "prediction_at", EventTimeColumns: []string{"event_at"}})
	if err == nil || !strings.Contains(err.Error(), "expected 2") {
		t.Fatalf("expected row-width error, got %v", err)
	}
}

func TestRunEmptyDatasetFails(t *testing.T) {
	path := writeCSV(t, "prediction_at,event_at\n")
	report, err := Run(path, Options{PredictionTimeColumn: "prediction_at", EventTimeColumns: []string{"event_at"}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed() || report.Issues[0].Rule != "empty_dataset" {
		t.Fatalf("expected empty dataset issue, got %+v", report)
	}
}

func TestParseTimestampAssumesUTCForDateOnly(t *testing.T) {
	got, err := parseTimestamp("2026-10-17")
	if err != nil {
		t.Fatal(err)
	}
	if got.Location() != time.UTC || got.Hour() != 0 {
		t.Fatalf("expected UTC midnight, got %s (%s)", got, got.Location())
	}
}
