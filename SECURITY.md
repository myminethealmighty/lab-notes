# Security Policy

## Supported versions

This repository is a local performance lab and sample Customer API stack. There is no long-term support matrix yet. Security fixes apply to the default branch when the project is published.

## Reporting a vulnerability

**Prefer GitHub Security Advisories** (private) once this repo is on GitHub:

1. Open the repository on GitHub.
2. Use **Security → Advisories → New draft security advisory** (or “Report a vulnerability” if enabled).
3. Include steps to reproduce, affected app (`apps/php`, `apps/go`, or `apps/rust`), and impact.

Until a public GitHub remote exists, contact the maintainer privately via GitHub once the project is published.

### Do not

- Open a **public** issue for vulnerabilities, leaked credentials, or secret material.
- Commit `.env` files, API keys, tokens, or real customer data.
- Paste secrets into pull requests or discussions.

## Scope notes

- Lab defaults (database names, local ports, sample seeds) are for local experiments only.
- Benchmark and monitoring configs are not a production hardening guide.
- If you find a secret in history or docs, report it privately and rotate the credential; do not discuss the value in public channels.

## Response

Maintainers will acknowledge private reports when possible and may ask for more detail. Fixes may land as coordinated disclosures after a patch is ready.
