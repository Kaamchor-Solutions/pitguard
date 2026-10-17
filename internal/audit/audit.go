package audit

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Options describes which timestamp columns to verify in a feature export.
type Options struct {
	PredictionTimeColumn    string
	EventTimeColumns        []string
	AvailabilityTimeColumns []string
	SourceDelay             time.Duration
	MaxAge                  time.Duration
	MaxIssues               int
}

// Issue identifies a row-level timestamp contract violation. Record numbers are
// logical CSV record numbers including the header (so the first data row is 2).
type Issue struct {
	Record  int    `json:"record"`
	Column  string `json:"column"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Report is safe to serialize as JSON for CI consumers.
type Report struct {
	File            string  `json:"file"`
	RowsScanned     int     `json:"rows_scanned"`
	IssuesCount     int     `json:"issues_count"`
	Issues          []Issue `json:"issues"`
	IssuesTruncated bool    `json:"issues_truncated,omitempty"`
}

// Passed reports whether all configured checks passed.
func (r Report) Passed() bool { return r.IssuesCount == 0 }

// Run scans a CSV without loading the full dataset into memory.
func Run(path string, opts Options) (Report, error) {
	if strings.TrimSpace(opts.PredictionTimeColumn) == "" {
		return Report{}, fmt.Errorf("prediction-time column is required")
	}
	if len(opts.EventTimeColumns) == 0 && len(opts.AvailabilityTimeColumns) == 0 {
		return Report{}, fmt.Errorf("at least one event-time or availability-time column is required")
	}
	if opts.SourceDelay < 0 {
		return Report{}, fmt.Errorf("source delay cannot be negative")
	}
	if opts.MaxAge < 0 {
		return Report{}, fmt.Errorf("maximum age cannot be negative")
	}
	if opts.MaxIssues <= 0 {
		opts.MaxIssues = 25
	}

	f, err := os.Open(path)
	if err != nil {
		return Report{}, fmt.Errorf("open CSV: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.ReuseRecord = false
	header, err := r.Read()
	if err != nil {
		if err == io.EOF {
			return Report{}, fmt.Errorf("CSV is empty; expected a header row")
		}
		return Report{}, fmt.Errorf("read CSV header: %w", err)
	}
	if len(header) == 0 {
		return Report{}, fmt.Errorf("CSV header has no columns")
	}

	indices := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimSpace(name)
		header[i] = name
		if name == "" {
			return Report{}, fmt.Errorf("CSV header column %d is blank", i+1)
		}
		if _, exists := indices[name]; exists {
			return Report{}, fmt.Errorf("CSV header has duplicate column %q", name)
		}
		indices[name] = i
	}

	wanted := append([]string{opts.PredictionTimeColumn}, opts.EventTimeColumns...)
	wanted = append(wanted, opts.AvailabilityTimeColumns...)
	for _, name := range wanted {
		if _, ok := indices[name]; !ok {
			return Report{}, fmt.Errorf("column %q was not found in the CSV header", name)
		}
	}

	report := Report{File: path, Issues: make([]Issue, 0)}
	for recordNo := 2; ; recordNo++ {
		record, readErr := r.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return report, fmt.Errorf("read CSV record %d: %w", recordNo, readErr)
		}
		if len(record) != len(header) {
			return report, fmt.Errorf("CSV record %d has %d fields; expected %d", recordNo, len(record), len(header))
		}
		report.RowsScanned++
		checkRecord(&report, recordNo, record, indices, opts)
	}

	if report.RowsScanned == 0 {
		addIssue(&report, opts.MaxIssues, Issue{
			Record:  0,
			Column:  opts.PredictionTimeColumn,
			Rule:    "empty_dataset",
			Message: "CSV has a header but no data records",
		})
	}
	return report, nil
}

func checkRecord(report *Report, recordNo int, record []string, indices map[string]int, opts Options) {
	predictionRaw := strings.TrimSpace(record[indices[opts.PredictionTimeColumn]])
	if predictionRaw == "" {
		addIssue(report, opts.MaxIssues, Issue{recordNo, opts.PredictionTimeColumn, "missing_timestamp", "prediction timestamp is blank"})
		return
	}
	prediction, err := parseTimestamp(predictionRaw)
	if err != nil {
		addIssue(report, opts.MaxIssues, Issue{recordNo, opts.PredictionTimeColumn, "invalid_timestamp", fmt.Sprintf("cannot parse prediction timestamp %q", predictionRaw)})
		return
	}

	for _, column := range opts.EventTimeColumns {
		raw := strings.TrimSpace(record[indices[column]])
		if raw == "" {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "missing_timestamp", "feature event timestamp is blank"})
			continue
		}
		eventTime, parseErr := parseTimestamp(raw)
		if parseErr != nil {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "invalid_timestamp", fmt.Sprintf("cannot parse feature event timestamp %q", raw)})
			continue
		}
		if eventTime.After(prediction) {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "future_event_time", fmt.Sprintf("feature event time %s is after prediction time %s", eventTime.Format(time.RFC3339Nano), prediction.Format(time.RFC3339Nano))})
			continue
		}
		if opts.MaxAge > 0 && prediction.Sub(eventTime) > opts.MaxAge {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "stale_feature", fmt.Sprintf("feature event time is older than the maximum age of %s", opts.MaxAge)})
		}
	}

	availabilityCutoff := prediction.Add(-opts.SourceDelay)
	for _, column := range opts.AvailabilityTimeColumns {
		raw := strings.TrimSpace(record[indices[column]])
		if raw == "" {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "missing_timestamp", "feature availability timestamp is blank"})
			continue
		}
		availableAt, parseErr := parseTimestamp(raw)
		if parseErr != nil {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "invalid_timestamp", fmt.Sprintf("cannot parse feature availability timestamp %q", raw)})
			continue
		}
		if availableAt.After(availabilityCutoff) {
			addIssue(report, opts.MaxIssues, Issue{recordNo, column, "late_availability", fmt.Sprintf("feature became available at %s, after the permitted cutoff %s", availableAt.Format(time.RFC3339Nano), availabilityCutoff.Format(time.RFC3339Nano))})
		}
	}
}

func addIssue(report *Report, limit int, issue Issue) {
	report.IssuesCount++
	if len(report.Issues) < limit {
		report.Issues = append(report.Issues, issue)
	} else {
		report.IssuesTruncated = true
	}
}

func parseTimestamp(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp format")
}
