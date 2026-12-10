# Security policy

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub:
**Security → Report a vulnerability** on this repository. Do not open a public
issue.

Include what you found, how to reproduce it, and the version affected. You will
get an answer within 7 days, and a fix or a plan within 30.

## Supported versions

Only the latest release gets security fixes.

## What this library does to stay safe

- **Signing**: every request is signed with HMAC-SHA256 using your secret key.
  The key never leaves the process and is never sent to Flow.
- **No secrets in errors**: GET requests carry the API key and signature in
  the URL. Transport errors are stripped of the query string before they are
  returned, so they can be logged safely.
- **Callbacks are not trusted**: Flow's callbacks are not signed. The handlers
  read only the token and fetch the real status from Flow's API.
- **Bounded input**: Flow responses are read up to 8 MiB, and callback bodies
  up to 64 KiB.
- **No dependencies**: standard library only, so there is no third-party code
  in your build.
- **Pipeline**: tests run with the race detector at 100% coverage, alongside
  fuzzing, golangci-lint (gosec included), govulncheck and gitleaks. Every
  GitHub Action is pinned to a commit SHA, and Dependabot keeps them current.
