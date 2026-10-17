# Contributing

Thanks for considering a contribution. `pitguard` is intentionally narrow: it checks declared timestamp provenance in CSV feature exports. Please discuss larger scope changes before investing in a broad implementation.

## Before opening an issue

- Search existing issues for the same problem or proposal.
- For bug reports, include the `pitguard version` output, the command used, expected behavior, actual behavior, and a small reproducible CSV when possible.
- Remove or synthesize personal, customer, proprietary, and otherwise sensitive data before sharing any input or logs.

## Development setup

Use Go 1.23 or newer. From the repository root:

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o pitguard ./cmd/pitguard
```

The project currently has no third-party Go module dependencies. Keep changes focused, add or update tests for behavioral changes, and update the README or [`docs/semantics.md`](docs/semantics.md) whenever user-visible behavior or timestamp rules change.

## Pull requests

- Explain the problem and the intended behavior change.
- Include tests for new rules, edge cases, or regressions.
- Keep CLI output and JSON compatibility in mind; document any intentional changes.
- Do not commit generated executables, private datasets, or secrets.
- Confirm the formatting and checks above pass before requesting review.

There is no contributor license agreement. Contributions are submitted under the repository's MIT license.
