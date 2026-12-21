package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/steipete/goplaces"
)

func TestRunRoute(t *testing.T) {
	for _, tc := range []struct {
		command       string
		mode          string
		radius, limit float64
	}{
		{"route coffee --from A --to B", "DRIVE", 1000, 5},
		{"route coffee --from=A --to=B --mode=WALK --radius-m=1200 --max-waypoints=3 --limit=2", "WALK", 1200, 2},
		{"route coffee --from A --to B --radius 2500", "DRIVE", 2500, 5},
	} {
		t.Run(tc.command, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				switch r.URL.Path {
				case routesComputePath:
					if body["travelMode"] != tc.mode {
						t.Errorf("mode = %v", body["travelMode"])
					}
					_, _ = w.Write([]byte("{\"routes\":[{\"polyline\":{\"encodedPolyline\":\"_p~iF~ps|U_ulLnnqC_mqNvxq`@\"}}]}"))
				case placesSearchPath:
					assertNestedFloat(t, body, tc.radius, "locationBias", "circle", "radius")
					assertNestedFloat(t, body, tc.limit, "pageSize")
					_, _ = w.Write([]byte(`{"places":[{"id":"abc","displayName":{"text":"Cafe"}}]}`))
				default:
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
			}))
			defer server.Close()
			args := append(strings.Fields(tc.command), "--api-key=test-key", "--base-url="+server.URL, "--routes-base-url="+server.URL)
			if out := runOK(t, args...); !strings.Contains(out, "Route waypoints (3)") || !strings.Contains(out, "Cafe") {
				t.Fatalf("unexpected output: %s", out)
			}
			out := runOK(t, append(args, "--json")...)
			var result goplaces.RouteResponse
			if err := json.Unmarshal([]byte(out), &result); err != nil || len(result.Waypoints) != 3 {
				t.Fatalf("unexpected route JSON: %s", out)
			}
			if first := result.Waypoints[0].Results; len(first) != 1 || first[0].PlaceID != "abc" {
				t.Fatalf("unexpected first waypoint: %s", out)
			}
		})
	}
}

func TestRunRouteValidationError(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := Run([]string{
		"route",
		"coffee",
		"--from", "A",
		"--to", "B",
		"--mode", "FLY",
		"--api-key", "test-key",
	}, &stdout, &stderr)

	if exitCode != 2 {
		t.Fatalf("expected validation error exit code 2, got %d", exitCode)
	}
}

func TestRunRouteMissingFrom(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := Run([]string{
		"route",
		"coffee",
		"--to", "B",
		"--api-key", "test-key",
	}, &stdout, &stderr)

	if exitCode != 2 {
		t.Fatalf("expected validation error exit code 2, got %d", exitCode)
	}
}
