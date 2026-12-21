# Route Search

Route search samples waypoints along a route and runs a text search at each waypoint.

## CLI

```bash
goplaces route "coffee" --from "Seattle, WA" --to "Portland, OR" --max-waypoints 5
```

Options:

- `--mode` travel mode: DRIVE, WALK, BICYCLE, TWO_WHEELER, TRANSIT.
- `--radius-m` (alias `--radius`) sets the search radius per waypoint. Use a positive value up to 50,000 meters. The default is 1,000.
- `--max-waypoints` samples 1–20 points. The default is 5.
- `--limit` requests 1–20 results per waypoint. The default is 5.

Omit flags to use their defaults. The CLI rejects explicit zero values before calling Routes or Places. Zero values in Go’s `RouteRequest` still select defaults.

## Library

```go
response, err := client.Route(ctx, goplaces.RouteRequest{
    Query:        "coffee",
    From:         "Seattle, WA",
    To:           "Portland, OR",
    Mode:         "DRIVE",
    RadiusM:      1000,
    MaxWaypoints: 5,
    Limit:        5,
})
```

## Notes

- Requires the Google Routes API to be enabled.
- Waypoints are sampled evenly along the route polyline.
- Longitude interpolation follows the short crossing of the international date line. Malformed or out-of-range polyline coordinates are rejected before place searches.
