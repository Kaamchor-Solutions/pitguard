# Timestamp semantics

`pitguard` evaluates metadata timestamps row by row. It does not inspect feature values or reconstruct the upstream feature pipeline.

## The three timestamps

For each row, let `P` be the prediction time, `E` a configured source event time, and `A` a configured availability/created time.

- **Event-time rule:** `E <= P`. A source event after the prediction time is a `future_event_time` violation.
- **Availability rule:** `A <= P - source_delay`. A source that became available too late is a `late_availability` violation. `--source-delay` defaults to `0s`.
- **Optional freshness rule:** when `--max-age` is positive, require `P - E <= max_age`. Older source events are `stale_feature` violations.

The boundaries are inclusive. A timestamp exactly at prediction time passes the event-time rule; an availability timestamp exactly at the permitted cutoff passes the availability rule; an event exactly `max-age` old passes the freshness rule.

These rules are applied independently to every column supplied with the repeatable flags. One delay applies to all `--available-at` columns, and one maximum age applies to all `--event-time` columns. To use different limits for different sources, run separate audits.

## Missing and invalid values

Every configured timestamp must be nonblank and parseable. A missing or unparseable event/availability value is reported as an issue. If a row's prediction time is missing or invalid, `pitguard` reports that problem and skips the other timestamp checks for that row because there is no valid prediction time to compare against.

A CSV with a header but no data records fails with an `empty_dataset` issue. Invalid CSV structure (including inconsistent row field counts), missing configured columns, duplicate or blank headers, and an empty file are input errors rather than row-level timestamp issues.

## Accepted formats and time zones

The parser accepts:

- RFC3339 timestamps, with or without fractional seconds, such as `2026-10-17T10:00:00Z` or `2026-10-17T10:00:00.123+05:30`;
- a space-separated date and time with an explicit offset, such as `2026-10-17 10:00:00.123+05:30`;
- `YYYY-MM-DD HH:MM:SS` without a time-zone offset;
- `YYYY-MM-DD`;
- `YYYY/MM/DD HH:MM:SS`;
- `YYYY/MM/DD`.

RFC3339 and offset-qualified values retain their explicit offset. Date-only and zone-less date-time values are interpreted as UTC, not as the machine's local timezone. When timezone context matters, convert the source value to an explicit offset before auditing.

## Reports

The total violation count is independent of the number of retained issue examples. `--max-issues` controls examples only; the JSON report sets `issues_truncated` when more examples were found than retained. Record numbers count the header as record 1, so the first data record is record 2.

Exit code `0` means no violations, `1` means the audit completed with violations, and `2` means the command or input could not be processed.

## What a passing audit does not prove

A passing result means only that the supplied values satisfy the configured comparisons. `pitguard` cannot prove that the export's timestamps are accurate, that every relevant source is represented, or that feature values were actually computed from the stated source records. It is a useful CI guard for a declared timestamp contract, not a substitute for correct point-in-time feature generation, domain review, or broader leakage testing.
