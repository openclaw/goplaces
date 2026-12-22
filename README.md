<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/readme-banner-dark.png">
  <img src="docs/assets/readme-banner-light.png" alt="goplaces: places and routes, in Go. Example output of goplaces search coffee.">
</picture>

[![CI](https://img.shields.io/github/actions/workflow/status/openclaw/goplaces/ci.yml?branch=main&style=flat-square&label=ci)](https://github.com/openclaw/goplaces/actions/workflows/ci.yml)
[![GitHub release](https://img.shields.io/github/v/release/openclaw/goplaces?style=flat-square)](https://github.com/openclaw/goplaces/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26.8-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/dl/)
[![License](https://img.shields.io/github/license/openclaw/goplaces?style=flat-square)](LICENSE)
[![Homebrew](https://img.shields.io/badge/Homebrew-openclaw%2Ftap-FBB040?style=flat-square&logo=homebrew&logoColor=black)](https://github.com/openclaw/homebrew-tap/blob/main/Formula/goplaces.rb)
[![Docs](https://img.shields.io/badge/docs-goplaces.sh-3b82f6?style=flat-square)](https://goplaces.sh)

**goplaces** searches Google Places and Routes from your terminal or your Go code. Find places, look up details and photos, get directions, or search along a route, as readable text or JSON.

[Install](#install) · [Quick start](#quick-start) · [Commands](#commands) · [Documentation](https://goplaces.sh) · [Changelog](CHANGELOG.md)

## Install

Homebrew installs the published binary on macOS or Linux:

```sh
brew install openclaw/tap/goplaces
```

If you installed the retired Cask, run `brew uninstall --cask goplaces` first, then install the Formula.

With Go 1.26.8 or newer:

```sh
go install github.com/steipete/goplaces/cmd/goplaces@latest
```

Prebuilt archives and checksums are available from [GitHub Releases](https://github.com/openclaw/goplaces/releases/latest).

## Quick start

Enable **Places API (New)** in a Google Cloud project, create an API key, then run:

```sh
export GOOGLE_PLACES_API_KEY="..."
goplaces search "coffee near Central Park" --limit 5
goplaces search "coffee near Central Park" --limit 5 --json
```

The default output is compact text for people; `--json` emits the response shape for scripts and agents. See [API key setup](docs/api-key-setup.md) for API enablement, key restrictions, billing, and quota guidance.

## Commands

| Command | What it does |
| --- | --- |
| [`search`](https://goplaces.sh/commands/search.html) | Finds places by text, filters, and optional location bias. |
| [`nearby`](https://goplaces.sh/commands/nearby.html) | Finds places inside a latitude, longitude, and radius. |
| [`autocomplete`](https://goplaces.sh/commands/autocomplete.html) | Returns place and query suggestions for partial input. |
| [`details`](https://goplaces.sh/commands/details.html) | Fetches place details, with optional reviews and photos. |
| [`photo`](https://goplaces.sh/commands/photo.html) | Resolves a Places photo resource to a media URL. |
| [`resolve`](https://goplaces.sh/commands/resolve.html) | Resolves free-form location text to place candidates. |
| [`route`](https://goplaces.sh/commands/route.html) | Samples a route and searches for places near its waypoints. |
| [`directions`](https://goplaces.sh/commands/directions.html) | Returns distance, duration, warnings, and optional steps. |

Run `goplaces <command> --help` for the current flags. Long flags accept both `--flag value` and `--flag=value`. Omit a flag to use its default. Blank or missing filter values, including empty entries in comma-separated lists, fail before any API call. For example, stop paginating when the next token is empty. Passing `--page-token "$token"` with an empty token is an error.

Explicit route radii and waypoint counts must be positive, as must each supplied photo dimension.

The `route` and `directions` commands also require **Routes API**. Directions default to walking with metric units and support driving comparisons, route modifiers, and departure or transit arrival times.

## Configuration

The CLI reads `GOOGLE_PLACES_API_KEY`. In Go, pass the key in `Options.APIKey`. One key can access both APIs when they are enabled in the same Google Cloud project.

Use these CLI endpoint overrides for tests, proxies and mock servers. See [macOS proxy certificates](docs/api-key-setup.md#macos-proxy-certificates) for custom trust bundles.

| Environment variable | Default |
| --- | --- |
| `GOOGLE_PLACES_BASE_URL` | `https://places.googleapis.com/v1` |
| `GOOGLE_ROUTES_BASE_URL` | `https://routes.googleapis.com` |
| `GOOGLE_DIRECTIONS_BASE_URL` | `https://routes.googleapis.com` |

Alternatively, read a plain text key file directly inside goplaces, without putting the key in arguments or exporting it to the environment:

```sh
chmod 0600 /path/to/places-api-key
goplaces --api-key-file /path/to/places-api-key search "coffee near Central Park"
```

Trailing newlines (LF or CRLF) are accepted. An explicit `--api-key-file` overrides `GOOGLE_PLACES_API_KEY`; combining it with an explicit `--api-key` fails. An unreadable or empty file fails without falling back to the environment. The opened file must be regular and have no group or other permissions (use `0600` or `0400`). File input is unavailable on Windows because POSIX mode bits cannot verify its ACL; the existing env and flag options remain available. This does not protect against code running as the same OS user that can read the file, or automatically remove a key already exported by a host application.

Global flags include `--api-key`, `--api-key-file`, `--timeout`, `--json`, and `--no-color`. Command-specific examples and response details live at [goplaces.sh](https://goplaces.sh).

Color output follows the [NO_COLOR convention](https://no-color.org/): a nonempty `NO_COLOR` value disables color; an empty value does not. `--no-color` always disables color, as does an unset or `dumb` terminal type.

## Go client

The root module exposes the same search, nearby, autocomplete, details, photo, resolve, route, and directions workflows as typed Go methods.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/steipete/goplaces"
)

func main() {
	client := goplaces.NewClient(goplaces.Options{APIKey: os.Getenv("GOOGLE_PLACES_API_KEY")})
	result, err := client.Search(context.Background(), goplaces.SearchRequest{Query: "coffee", Limit: 5})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(result.Results))
}
```

See the [Go package reference](https://pkg.go.dev/github.com/steipete/goplaces) for exported request and response types and the [client reference notes](docs/client-reference.md) for request-specific behavior. The project's intended scope and compatibility boundaries are in [VISION.md](VISION.md).

## Development

Go 1.26.8 is the minimum supported version. Development and official builds use Go 1.27.5 for the latest standard-library security fixes; Go's automatic toolchain selection uses the version pinned in `go.mod`.

```sh
go mod download
go build ./...
make lint test coverage
```

Authenticated end-to-end tests are optional; see [development notes](docs/development.md).

## License

MIT. See [LICENSE](LICENSE).
