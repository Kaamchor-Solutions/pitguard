package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Kaamchor-Solutions/pitguard/internal/audit"
)

const version = "0.1.0"

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("column name cannot be blank")
	}
	*s = append(*s, strings.TrimSpace(value))
	return nil
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	case "audit":
		return runAudit(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pitguard audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	predictionColumn := fs.String("prediction-time", "", "column containing the time the model prediction would be made (required)")
	var eventColumns, availabilityColumns stringList
	fs.Var(&eventColumns, "event-time", "feature source event-time column; may be repeated")
	fs.Var(&availabilityColumns, "available-at", "feature source availability/created-time column; may be repeated")
	delayText := fs.String("source-delay", "0s", "minimum source ingestion delay (Go duration, e.g. 15m or 2h)")
	maxAgeText := fs.String("max-age", "", "maximum allowed age for event-time values (e.g. 30d as 720h; omitted disables this check)")
	jsonOutput := fs.Bool("json", false, "emit a machine-readable JSON report")
	maxIssues := fs.Int("max-issues", 25, "maximum issue examples to include in the report")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: pitguard audit [flags] <feature-export.csv>")
		fmt.Fprintln(stderr, "Use --help to list flags. Checks feature event/availability timestamps against prediction time.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "expected exactly one CSV file")
		fs.Usage()
		return 2
	}
	delay, err := time.ParseDuration(*delayText)
	if err != nil {
		fmt.Fprintf(stderr, "invalid --source-delay: %v\n", err)
		return 2
	}
	var maxAge time.Duration
	if *maxAgeText != "" {
		maxAge, err = time.ParseDuration(*maxAgeText)
		if err != nil {
			fmt.Fprintf(stderr, "invalid --max-age: %v\n", err)
			return 2
		}
	}

	report, err := audit.Run(fs.Arg(0), audit.Options{
		PredictionTimeColumn:    *predictionColumn,
		EventTimeColumns:        eventColumns,
		AvailabilityTimeColumns: availabilityColumns,
		SourceDelay:             delay,
		MaxAge:                  maxAge,
		MaxIssues:               *maxIssues,
	})
	if err != nil {
		if *jsonOutput {
			_ = json.NewEncoder(stdout).Encode(map[string]string{"error": err.Error()})
		} else {
			fmt.Fprintf(stderr, "pitguard: %v\n", err)
		}
		return 2
	}
	if *jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintf(stderr, "pitguard: write JSON report: %v\n", err)
			return 2
		}
	} else {
		writeTextReport(stdout, report)
	}
	if !report.Passed() {
		return 1
	}
	return 0
}

func writeTextReport(out io.Writer, report audit.Report) {
	status := "PASS"
	if !report.Passed() {
		status = "FAIL"
	}
	fmt.Fprintf(out, "%s rows=%d issues=%d file=%s\n", status, report.RowsScanned, report.IssuesCount, report.File)
	for _, issue := range report.Issues {
		fmt.Fprintf(out, "record %d [%s] %s: %s\n", issue.Record, issue.Rule, issue.Column, issue.Message)
	}
	if report.IssuesTruncated {
		fmt.Fprintln(out, "... additional issues omitted; increase --max-issues to see more")
	}
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "pitguard - point-in-time feature timestamp checks for CSV ML exports")
	fmt.Fprintln(out, "\nCommands:")
	fmt.Fprintln(out, "  audit   Check feature event and availability times against prediction time")
	fmt.Fprintln(out, "  version Print version")
	fmt.Fprintln(out, "  help    Show this help")
	fmt.Fprintln(out, "\nRun 'pitguard audit --help' for audit options.")
}
