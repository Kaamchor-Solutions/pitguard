# pitguard

**A small, offline Go CLI for checking timestamp provenance in CSV machine-learning feature exports.** `pitguard` checks whether source events and source availability times are consistent with the time a prediction would have been made, and can optionally enforce a maximum event-time lookback.

It is a focused preflight check for local workflows and CI—not a general-purpose or complete data-leakage detector.

## What it checks

- **Future events:** every configured source event time must be at or before the row's prediction time.
- **Late availability:** every configured source availability/created time must be no later than `prediction time - source delay`.
- **Stale events (optional):** every configured event time must be within `--max-age` of prediction time.

The checks use provenance columns you name; they do not infer provenance from feature values. See [Timestamp semantics](docs/semantics.md) for boundary rules, parsing, and important limitations.

## Install

Requires **Go 1.23 or newer**. The CLI has no third-party Go module dependencies.

Install the latest published version with:

```sh
go install github.com/Kaamchor-Solutions/pitguard/cmd/pitguard@latest
```

Or build from a checkout:

```sh
git clone https://github.com/Kaamchor-Solutions/pitguard.git
cd pitguard
go build -o pitguard ./cmd/pitguard
```

The source repository does not track prebuilt executables. On Windows, build with `go build -o pitguard.exe ./cmd/pitguard`.

## Quick start

Run an audit against a CSV containing prediction, event, and availability timestamps:

```sh
./pitguard audit \
  --prediction-time prediction_at \
  --event-time customer_history_event_at \
  --available-at customer_history_available_at \
  --source-delay 15m \
  --max-age 720h \
  features.csv
```

For a source event at `09:45`, availability at `09:30`, and prediction at `10:00`, a `15m` delay allows availability through `09:45` (inclusive). The `720h` maximum age is 30 days. Go duration syntax is used; use `720h` rather than `30d`.

Try the included fixtures from the repository root:

```sh
# Expected to report violations and exit 1
go run ./cmd/pitguard audit \
  --prediction-time prediction_at \
  --event-time source_event_at \
  --available-at source_available_at \
  --source-delay 15m \
  examples/features.csv

# Expected to pass and exit 0
go run ./cmd/pitguard audit \
  --prediction-time prediction_at \
  --event-time source_event_at \
  --available-at source_available_at \
  --source-delay 15m \
  examples/clean-features.csv
```

## Check multiple sources

Repeat `--event-time` and `--available-at` to check multiple columns:

```sh
pitguard audit \
  --prediction-time booked_at \
  --event-time account_history_event_at \
  --event-time clinic_schedule_event_at \
  --available-at account_history_created_at \
  --available-at clinic_schedule_ingested_at \
  --source-delay 10m \
  examples/features.csv
```

All configured event columns share the same `--max-age`, and all availability columns share the same `--source-delay`. Run separate audits when sources require different settings.

## CLI reference

```text
pitguard audit [flags] <feature-export.csv>
```

| Flag | Required | Default | Meaning |
| --- | --- | --- | --- |
| `--prediction-time` | Yes | — | Column containing the time the model prediction would be made. |
| `--event-time` | At least one event or availability column is required | — | Source event-time column; may be repeated. |
| `--available-at` | At least one event or availability column is required | — | Source availability/created-time column; may be repeated. |
| `--source-delay` | No | `0s` | Minimum source ingestion delay applied to every `--available-at` column. |
| `--max-age` | No | Disabled | Maximum age applied to every `--event-time` column; for example, `720h`. |
| `--json` | No | `false` | Emit a machine-readable JSON report. |
| `--max-issues` | No | `25` | Maximum number of issue examples to retain in the report; the total count is still reported. |

Run `pitguard help` or `pitguard audit --help` for command help. Put flags before the CSV path.

## Output and exit codes

Text output gives a summary followed by retained issue examples. With `--json`, a successful audit produces a report like:

```json
{
  "file": "examples/features.csv",
  "rows_scanned": 2,
  "issues_count": 1,
  "issues": [
    {
      "record": 3,
      "column": "source_event_at",
      "rule": "future_event_time",
      "message": "feature event time is after prediction time"
    }
  ]
}
```

The message above is shortened for readability. `issues_count` is the total number of violations even when issue examples are capped. Record numbers are logical CSV record numbers including the header, so the first data row is record 2.

| Exit code | Meaning |
| --- | --- |
| `0` | Input was valid and all configured checks passed. |
| `1` | Audit completed, but one or more timestamp checks failed (including an empty data set). |
| `2` | Invalid command or input, such as a missing column, malformed CSV, or unparseable timestamp. |

## Use in GitHub Actions

```yaml
- uses: actions/checkout@v4
- uses: actions/setup-go@v5
  with:
    go-version: '1.23'
- name: Check point-in-time feature timestamps
  run: |
    go run ./cmd/pitguard audit \
      --prediction-time prediction_at \
      --event-time source_event_at \
      --available-at source_available_at \
      --source-delay 15m \
      --json data/features.csv
```

A violation exits non-zero, so it fails the job. Store JSON output as a CI artifact if you want the report available after the run.

## CSV and timestamps

The input must be a CSV with a nonempty header, unique nonblank column names, and the same number of fields on every data record. Every configured timestamp value must be present and parseable. A header-only CSV is reported as a failed audit. The scanner processes one record at a time rather than loading the full file into memory.

Supported timestamps include RFC3339/RFC3339Nano, `YYYY-MM-DD HH:MM:SS`, `YYYY-MM-DD`, `YYYY/MM/DD HH:MM:SS`, and `YYYY/MM/DD`. Zone-less timestamps are interpreted as UTC. Prefer timezone-qualified values such as `2026-10-17T10:00:00Z` when the source timezone is known.

## Scope and limitations

`pitguard` checks only the named timestamp metadata. It cannot verify that source timestamps are truthful, infer provenance from arbitrary feature values, or reproduce the feature-generation logic. It does not detect train/test row overlap, group leakage, target leakage, statistical drift, or feature-distribution problems. It supports CSV only; Parquet, YAML configuration, per-source delay/lookback settings, and GitHub annotations are not implemented.

For the rationale and competitor context behind this narrow use case, see [`market-gap.md`](market-gap.md). That note is a product hypothesis, not evidence of validated demand.

## Development

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o pitguard ./cmd/pitguard
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidance and [SECURITY.md](SECURITY.md) for vulnerability reporting.

## Who builds this

Built by [Kaamchor](https://bekaamchor.com/?utm_source=github&utm_medium=readme&utm_campaign=pitguard),
a small team that connects the tools a business already uses to AI, with a person keeping the
final say. If this looks like a problem you have,
[book a free 30-minute call](https://bekaamchor.com/contact?utm_source=github&utm_medium=readme&utm_campaign=pitguard)
or write to [hello@bekaamchor.com](mailto:hello@bekaamchor.com).
More: [demos](https://github.com/Kaamchor-Solutions/demos) ·
[all Kaamchor repos](https://github.com/Kaamchor-Solutions).

## License

MIT. See [`LICENSE`](LICENSE).
