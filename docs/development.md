# Development

The repository keeps Go 1.26.8 as its minimum version and selects Go 1.27.5 through the `toolchain` directive in `go.mod`. Use Go 1.27.5 for development and builds so standard-library security fixes are included.

## Local checks

```sh
go mod download
go build ./...
make lint test coverage
```

The coverage target enforces the repository's coverage threshold. The CI workflow also runs workflow linting, static analysis, security scanners, release configuration checks, and credential-free release builds.

Use `make lint-check` to check formatting without modifying files. CI runs golangci-lint 2.16.0 (including Staticcheck), gosec 2.30.0, deadcode 0.54.0 and govulncheck 1.11.0. macOS and Windows also run race tests.

Node 26.15.1 checks the documentation metadata and generated index. The macOS audit uses ShellCheck 0.12.0 and GoReleaser 2.20.6 for credential-free snapshot builds.

The macOS audit and credential-free release checks use the Apple Silicon `xcode-27` runner (macOS 27). The existing Mach-O checks still require macOS 13.0 for both shipped Darwin architectures.

## Authenticated end-to-end tests

End-to-end tests are optional because they call Google services and incur normal quota or billing usage.

```sh
export GOOGLE_PLACES_API_KEY="..."
make e2e
```

The suite accepts these overrides for controlled proxies, mock servers, and test fixtures:

- `GOOGLE_PLACES_E2E_BASE_URL`
- `GOOGLE_PLACES_E2E_QUERY`
- `GOOGLE_PLACES_E2E_LANGUAGE`
- `GOOGLE_PLACES_E2E_REGION`
- `GOOGLE_PLACES_E2E_LAT`, `GOOGLE_PLACES_E2E_LNG` and `GOOGLE_PLACES_E2E_RADIUS_M` for nearby search
- `GOOGLE_PLACES_E2E_PHOTO_PLACE_ID` or `GOOGLE_PLACES_E2E_PHOTO_QUERY` for photo lookup
- `GOOGLE_DIRECTIONS_E2E_BASE_URL`
- `GOOGLE_PLACES_E2E_DIRECTIONS_FROM`
- `GOOGLE_PLACES_E2E_DIRECTIONS_TO`
