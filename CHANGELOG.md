# Changelog

## Unreleased

## 0.5.4 - 2026-12-22

**Highlights:** A blank or missing option value could silently drop a filter, restart paging, or trigger extra requests that Google bills for. goplaces now reports an error before sending any request.

- Reject blank or missing CLI flag values before calling Google, so empty filters, page tokens, and route times cannot silently change the request.

## 0.5.3 - 2026-12-21

**Highlights:** Fix HTTPS requests behind corporate proxies on macOS by honoring the configured CA bundle.

- Honor `SSL_CERT_FILE` and `SSL_CERT_DIR` in macOS CLI builds using Go 1.27 or later. Thanks @Sir-Get-Stuff-Done (#108).
- Wait seven days before Dependabot proposes new Go module and GitHub Actions versions.

## 0.5.2 - 2026-12-21

**Highlights:** Prevent billable Google requests for invalid zero route and photo options and ship Go 1.27.5 security fixes.

- Reject explicit zero route radii, waypoint counts and photo dimensions before making an API request. Omitted flags and Go request defaults are unchanged.
- Security: build release binaries with Go 1.27.5 for standard library fixes and use patched Node 26.15.1 for documentation tests. Thanks @joshavant (#113, #112).
- Build: refresh golangci-lint, deadcode, govulncheck, ShellCheck, GoReleaser and the documentation and CodeQL actions. Keep Go 1.26.8 as the minimum.
- Development: use the tiny AWS Crabbox class and automatic root disk sizing for routine checks.

## 0.5.1 - 2026-12-05

**Highlights:** Fix Go runtime vulnerability GO-2026-6859 in release binaries and update GoReleaser for its generated-package security fix.

- Security: build, test, and verify releases with Go 1.27.4 to fix GO-2026-6859 while retaining the Go 1.26.8 minimum; update deadcode to 0.53.0 and govulncheck to 1.10.0.
- Build: update GoReleaser to 2.20.3 for its generated-package security fix, setup-go to 7.1.0, and the documentation-test runtime to Node 26.13.1.
- Use the shared Crabbox skill for maintainer proof instead of a vendored workflow copy; document installation and preserve repository approval rules.

## 0.5.0 - 2026-11-05

**Highlights:** Read API keys from private files with `--api-key-file`, keeping keys out of command arguments and environment variables.

- CLI: add `--api-key-file PATH` with enforced private POSIX file permissions, env precedence, explicit-key conflict checks, and secret-free errors. Thanks @toruvieI.
- Build: update Kong to 1.17.0 and the documentation-test runtime to Node 26.13.0, retaining the Go 1.26.8 minimum and Go 1.27.3 build toolchain.

- CI: run CodeQL weekly and on pull requests or manual dispatch, retaining Actions, Go, and JavaScript analysis without duplicate scans on every main push.

- Build: update golangci-lint to 2.15.0, gosec to 2.30.0, and GoReleaser to 2.19.0; remove the temporary Go 1.27 importer workaround now supported upstream.

## 0.4.14 - 2026-10-20

**Highlights:** Fix reachable Go certificate-validation vulnerabilities in source builds and signed releases.

- Security: build source, CI, and releases with Go 1.27.3 to fix reachable certificate-validation advisory GO-2026-6809 while retaining the Go 1.26.8 minimum.

- CI: move macOS audits and credential-free release checks to macOS 27 runners while retaining the macOS 13.0 binary minimum.
## 0.4.13 - 2026-10-16

**Highlights:** Signed and notarized releases now ship through GitHub Actions with verified Homebrew updates.

- Release: publish through the shared GitHub Actions pipeline with signed, notarized macOS archives, a macOS 13 minimum gate, independent verification, and verified Homebrew handoff.
- Release: resume published releases without rejecting their `draft: false` state.
- Build: update setup-node to 7.1.0 and goreleaser-action to 7.3.0 for dependency fixes, Node installation validation, and verified GoReleaser binary cache reuse.

## 0.4.12 - 2026-10-11

**Highlights:** More reliable API errors and CLI validation, with Go standard-library security fixes and verified Homebrew Formula installs.

- Client: preserve endpoint override query parameters and opaque paths, retain HTTP error status when response reads fail, and reject JSON null results. (#73, #74, #75) - thanks @rudycelekli
- CLI: keep parse-error usage on stderr, enforce explicit result-limit bounds, report version output failures, and preserve Unicode shaping joiners in human results. (#64, #65, #67, #76) - thanks @rudycelekli
- Validation: reject malformed directions timestamps and conflicting or oversized nearby type filters; accept zero-radius autocomplete point biases. (#63, #70, #71) - thanks @rudycelekli
- Client: reject responses larger than 1 MiB without decoding truncated data, and report unhandled HTTP redirects as API errors instead of successful results.
- CLI: honor `NO_COLOR` only when its value is nonempty, preserving color when the variable is empty. (#81) - thanks @rudycelekli
- Security: build and test with Go 1.27.2 for standard-library vulnerability fixes while retaining the Go 1.26.8 minimum; update the pinned Node tooling to 26.11.1 and repair gosec's Go 1.27 export-data compatibility.
- Homebrew: install through a Formula (`brew install openclaw/tap/goplaces`) instead of the retired Cask; quarantine is preserved.
- Docs: preserve complete metadata descriptions across HTML quote styles and attribute order. (#68) - thanks @rudycelekli
- CI: clean failed Go and ShellCheck bootstrap installations so valid retries succeed, and remove temporary extraction data after success. (#69) - thanks @rudycelekli
- Build: update deadcode and the gosec importer to x/tools 0.52.0, and pin govulncheck 1.9.0 across CI and release verification.
- Build: update golangci-lint to 2.14.0, deadcode to 0.51.0, and the reviewed GitHub CLI pin to 2.102.0 so CI accepts the current Homebrew installation.
- CI: prevent early workflow-proof matches from triggering false failures through SIGPIPE on macOS.
- Release: refresh the reviewed producer and Homebrew handoff pins, and accept GitHub’s validated draft-to-published download URL transition without weakening asset identity checks.
- Release: bound inventory reads and CI polling, and reject incomplete API records before publication.

## 0.4.11 - 2026-09-13

- Release tooling: fix the Developer ID signing canary under the isolated producer home so signed macOS binaries publish again; v0.4.10 was tagged but shipped no binaries, and 0.4.11 contains everything listed under 0.4.10.

## 0.4.10 - 2026-09-13

**Highlights:** Security: cross-origin API redirects are refused and API keys are redacted from errors; routing across the date line is fixed.

- Security: reject cross-origin API redirects and redact API keys echoed in errors while preserving typed error causes.
- Route: sample correctly across the international date line, keep antipodal distances finite, and reject malformed upstream polylines before searching.
- Client: reject non-finite coordinates, radii, and ratings before API calls, with normal validation errors and CLI exit code 2.
- CLI: sanitize parser diagnostics so invalid arguments cannot emit terminal control sequences.
- Build: require Go 1.26.8 for upstream compiler and runtime fixes; update GoReleaser to 2.18.1, Node to 26.8.2, deadcode to 0.50.0, and govulncheck to 1.8.0 with matching release-verifier pins.
- CI: pin Actions by commit, test Windows with Go 1.27.1 and macOS with the race detector, verify documentation metadata, reject formatting drift, and avoid duplicate branch-push audits.
- CI: update the reviewed GitHub CLI pin to 2.100.0 so release contract tests accept the current Homebrew version installed by CI.
- Build: update Kong to 1.16.1, golangci-lint to 2.13.2, deadcode to 0.49.0, gosec to 2.29.0, govulncheck to 1.7.0, and setup-go to v7.

## 0.4.9 - 2026-08-24

- Release: 0.4.5 through 0.4.8 were tagged while bringing up the signed release automation and were never published; they carry the same code as this release.
- CLI: accept `--radius` as an alias for `--radius-m` on `search`, `nearby`, `autocomplete`, and `route`.
- Docs: validate generated llms metadata as plain text and keep the metadata helper import-safe. (#29) - thanks @vincentkoc
- Docs: rewrite the README around verified install, quick-start, and reference paths.
- Release: accept interpolated Cask URLs and make completed release reruns idempotent.
- Release: keep the pinned GitHub transport reusable across shell command substitutions.
- Release: accept the reviewed Homebrew revision of the pinned Node 26.5.0 toolchain.
- Release: bind the pinned Go toolchain to its canonical Homebrew root across isolated build and signing steps.
- Release: run credential-free release contract suites with the frozen jq 1.8.2 parser.
- Release: refresh the reviewed release toolchain pins to GitHub CLI 2.98.0, GoReleaser 2.17.1, Node 26.7.0, and Python 3.14.7.
- Release: accept the reviewed release-mac-app helper revision that scrubs package signing authority and narrows credential inheritance.
- Release: resolve the signing account's keychain domain in the Darwin codesign hook so official signing works under the producer's isolated HOME.
- Release: accept GitHub's release-body newline normalization, the untagged asset URLs GitHub serves for drafts, and its JWT-style Actions tokens.
- Release: match redirect headers without awk IGNORECASE so asset downloads work under the macOS awk the verifier runs on.
- Release: compare distinct verifier proof markers, since a run log archive repeats every line in both its aggregated and per-step entries.
- CI: install the reviewed GitHub CLI before the release contract suite instead of inheriting the runner image's version.
- Security: require Go 1.26.7 and scan both source and built binaries with pinned govulncheck. The 1.26.6 floor landed in #30 - thanks @vincentkoc
- Build: update golangci-lint to 2.13.1 and staticcheck to 0.8.1 for Go 1.27 support.
- CLI: report the tagged module version for `go install github.com/steipete/goplaces/cmd/goplaces@latest`; linked release versions still win and local builds remain `dev`.
- Release: sign and notarize official macOS binaries with the OpenClaw Foundation Developer ID while keeping ordinary and cross-platform builds credential-free.

## 0.4.4 - 2026-07-04

- CLI: accept space-separated negative numeric flag values such as coordinates. (#17) - thanks @technicalpickles
- Release: update GoReleaser to 2.16.0 and migrate Homebrew publishing from Formula to Cask.
- Build: refresh the required Go toolchain and update golangci-lint to 2.12.2.
- Docs: define project direction and compatibility policy.

## 0.4.3 - 2026-05-20

- Sanitize API error text before writing CLI errors to stderr.
- Apply directions `--avoid-*` flags to a driving comparison request when the primary mode is not driving.
- Release: publish Homebrew formula updates through `openclaw/tap`.
- Docs: point Homebrew install and release links at `openclaw/tap` and `openclaw/goplaces`.

## 0.4.2 - 2026-05-17

- Add CI audit checks for workflows, Staticcheck, gosec, govulncheck, and GoReleaser config.
- Make human output truncation UTF-8 safe and strip Unicode format controls.
- Run route waypoint searches in parallel and deduplicate repeated place results.
- Normalize and escape details/photo resource paths, including full `places/...` names and photo names already ending in `/media`.
- Surface public client methods in root package documentation and editor tooling.
- Accept full Routes API endpoint overrides for route search without duplicating `/directions/v2:computeRoutes`.
- Return full search and nearby response objects for JSON output, including `next_page_token`.
- Fix manual release dispatch tag handling to avoid shell interpolation and validate tag shape.
- Restore support for free (`0`) price-level search filters.

## 0.4.1 - 2026-05-17

- Harden Places request validation and human CLI output sanitization.
- Remove the advertised no-op `--verbose` flag.
- Add time-aware directions with `--departure-time` and transit-only `--arrival-time`. - thanks @voska

## 0.4.0 - 2026-05-04

- Add `business_status` to search, nearby, details, JSON output, and human CLI output. (#8) - thanks @doomsday-rgb
- Add drive-only `--avoid-tolls`, `--avoid-highways`, and `--avoid-ferries` direction flags backed by Routes API `routeModifiers`. (#7) - thanks @gabob23

## 0.3.0 - 2026-02-14

- Add user rating counts (`user_rating_count`) in search/nearby/details and CLI output (`Rating: 4.5 (532)`). (#3) - thanks @aligurelli
- Add `goplaces directions` on Routes API with walking default, units control (metric default), optional steps, and drive comparison. - thanks @joshp123

## 0.2.1 - 2026-01-23

- CLI: accept long flags with `--flag=value` (same behavior as space-separated).
- Docs: note `--flag=value` support for long flags.

## 0.2.0 - 2026-01-02

- Autocomplete suggestions for places and queries (client + CLI).
- Nearby search with included/excluded types and location restriction.
- Place photos in details plus photo media URL lookup.
- Route search along a driving route using the Routes API. (#1) — thanks @jamesbrooksco
- Added Routes API base URL override (`GOOGLE_ROUTES_BASE_URL`).
- Docs: expanded API key setup, inline CLI examples, and new feature docs.
- CI: upgrade golangci-lint v2; goreleaser build-only CI mode.

## 0.1.0 - 2026-01-02

- Go client for Google Places API (New).
- Text search with filters: keyword, type, open now, min rating, price levels.
- Location bias (lat/lng/radius) and pagination tokens.
- Place details with hours, phone, website, rating, price, types.
- Optional reviews in details (`IncludeReviews` / `--reviews`).
- Resolve free-form location strings to candidate places.
- Locale hints (language + region) for search/resolve/details.
- Typed models, validation errors, and API error surfacing.
- CLI commands: `search`, `details`, `resolve` with color output + `--json`.
- Env/flag config: API key, base URL, timeouts, verbose logging.
- Lint/format guardrails + >= 90% coverage gate.
- GitHub Actions CI for tests, coverage, and linting.
