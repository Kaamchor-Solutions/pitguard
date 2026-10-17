# Security policy

## Reporting a vulnerability

Please do not publish exploit details or sensitive sample data in a public issue. If GitHub private vulnerability reporting is enabled for this repository, use **Security → Report a vulnerability**. If it is not available, contact the Kaamchor-Solutions maintainers through a private contact channel listed on the organization's GitHub profile and include a concise description, impact, affected version or commit, and reproduction steps.

Please allow maintainers reasonable time to investigate and coordinate a fix before publicly disclosing a vulnerability. This prototype does not have a formal response-time SLA.

## Scope

`pitguard` is a command-line program that reads a local CSV file and writes an audit report to standard output. The CLI implementation has no network client and currently uses only the Go standard library. Users should still treat input files and generated reports according to their data-handling policies; do not attach confidential data to public reports or issues.

Until a supported-version policy is established, security fixes will be handled against the current default branch.
