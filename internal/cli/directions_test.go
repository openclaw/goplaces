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

func runDirections(t *testing.T, args ...string) (string, []map[string]any) {
	t.Helper()
	requests := make(chan map[string]any, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != routesComputePath || r.Header.Get("X-Goog-Api-Key") != "test-key" {
			t.Error("unexpected directions endpoint or key")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		select {
		case requests <- body:
		default:
			t.Error("unexpected additional directions request")
		}
		_, _ = w.Write([]byte(`{"routes":[{"description":"Main","legs":[{"distanceMeters":26084,"duration":"2215s","steps":[{"navigationInstruction":{"instructions":"Head north"}}]}]}]}`))
	}))
	defer server.Close()
	args = append(args, "--api-key=test-key", "--directions-base-url="+server.URL)
	out := runOK(t, append([]string{"directions"}, args...)...)
	got := make([]map[string]any, len(requests))
	for i := range got {
		got[i] = <-requests
	}
	return out, got
}

func TestRunDirectionsJSON(t *testing.T) {
	const departure = "2030-05-10T18:57:00-03:00"
	const arrival = "2030-05-10T19:57:00-03:00"
	for _, tc := range []struct {
		flags, travel, mode, depart, arrive string
	}{
		{"--from A --to B", "WALK", "WALKING", "", ""},
		{"--from=A --to=B --mode=walk --units=metric", "WALK", "WALKING", "", ""},
		{"--from-lat=-22.8112259 --from-lng=-43.2585631 --to-lat=-22.9837626 --to-lng=-43.2322048 --mode drive --departure-time " + departure, "DRIVE", "DRIVING", departure, ""},
		{"--from A --to B --mode transit --arrival-time " + arrival, "TRANSIT", "TRANSIT", "", arrival},
		{"--from=A --to=B --mode=bike", "BICYCLE", "BICYCLING", "", ""},
	} {
		t.Run(tc.flags, func(t *testing.T) {
			out, requests := runDirections(t, append(strings.Fields(tc.flags), "--json")...)
			if len(requests) != 1 || requests[0]["travelMode"] != tc.travel || requests[0]["units"] != "METRIC" {
				t.Fatalf("unexpected request: %v", requests)
			}
			body := requests[0]
			if tc.depart != "" && (body["departureTime"] != tc.depart || body["routingPreference"] != "TRAFFIC_AWARE") {
				t.Errorf("invalid driving departure: %v", body)
			}
			if tc.arrive != "" && body["arrivalTime"] != tc.arrive {
				t.Errorf("invalid transit arrival: %v", body)
			}
			var result goplaces.DirectionsResponse
			if err := json.Unmarshal([]byte(out), &result); err != nil {
				t.Fatal(err)
			}
			if result.Mode != tc.mode || result.DepartureTime != tc.depart || result.ArrivalTime != tc.arrive || result.DurationSeconds != 2215 {
				t.Fatalf("unexpected directions: %s", out)
			}
		})
	}
}

func TestRunDirectionsAcceptsSpaceSeparatedNegativeCoordinates(t *testing.T) {
	_, requests := runDirections(t, "--from-lat", "-22.8112259", "--from-lng", "-43.2585631", "--to-lat", "-22.9837626", "--to-lng", "-43.2322048", "--json")
	if len(requests) != 1 {
		t.Fatalf("requests: %v", requests)
	}
	body := requests[0]
	assertNestedFloat(t, body, -22.8112259, "origin", "location", "latLng", "latitude")
	assertNestedFloat(t, body, -43.2585631, "origin", "location", "latLng", "longitude")
	assertNestedFloat(t, body, -22.9837626, "destination", "location", "latLng", "latitude")
	assertNestedFloat(t, body, -43.2322048, "destination", "location", "latLng", "longitude")
}

func TestRunDirectionsModifiers(t *testing.T) {
	for _, tc := range []struct {
		flags        string
		travel, mode []string
	}{
		{"--mode=drive", []string{"DRIVE"}, []string{"DRIVING"}},
		{"--compare drive", []string{"WALK", "DRIVE"}, []string{"WALKING", "DRIVING"}},
		{"--mode driving --compare walk", []string{"DRIVE", "WALK"}, []string{"DRIVING", "WALKING"}},
	} {
		t.Run(tc.flags, func(t *testing.T) {
			out, requests := runDirections(t, append([]string{"--from=A", "--to=B", "--avoid-tolls", "--avoid-highways", "--avoid-ferries", "--json"}, strings.Fields(tc.flags)...)...)
			if len(requests) != len(tc.travel) {
				t.Fatalf("requests: %v", requests)
			}
			for i, body := range requests {
				if body["travelMode"] != tc.travel[i] {
					t.Errorf("wrong request order: %v", requests)
				}
				if tc.travel[i] == "DRIVE" {
					m, _ := body["routeModifiers"].(map[string]any)
					if m["avoidTolls"] != true || m["avoidHighways"] != true || m["avoidFerries"] != true {
						t.Errorf("missing driving modifiers: %v", body)
					}
				} else if _, present := body["routeModifiers"]; present {
					t.Errorf("unexpected walking modifiers: %v", body)
				}
			}
			var results []goplaces.DirectionsResponse
			if len(tc.mode) == 1 {
				var result goplaces.DirectionsResponse
				if err := json.Unmarshal([]byte(out), &result); err != nil {
					t.Fatal(err)
				}
				results = []goplaces.DirectionsResponse{result}
			} else if err := json.Unmarshal([]byte(out), &results); err != nil {
				t.Fatal(err)
			}
			if len(results) != len(tc.mode) {
				t.Fatalf("unexpected response: %s", out)
			}
			for i, want := range tc.mode {
				if results[i].Mode != want {
					t.Fatalf("wrong response order: %s", out)
				}
			}
		})
	}
}

func TestRunDirectionsHumanCompareWithSteps(t *testing.T) {
	out, requests := runDirections(t, "--from", "A", "--to", "B", "--compare", "drive", "--steps")
	if len(requests) != 2 || requests[0]["travelMode"] != "WALK" || requests[1]["travelMode"] != "DRIVE" {
		t.Fatalf("unexpected modes: %v", requests)
	}
	if !strings.Contains(out, "Directions (WALKING)") || !strings.Contains(out, "Directions (DRIVING)") || strings.Count(out, "Head north") != 2 {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestRunDirectionsValidationErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected directions request")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	for _, tc := range []struct{ flags, field string }{
		{"--from A --to B --mode plane", "mode"},
		{"--from A --to B --compare plane", "compare"},
		{"--from A --to B --mode walk --compare walking", "compare"},
		{"--from-lat 1 --to B", "from_location"},
		{"--from A --to-lng 2", "to_location"},
		{"--from A --to B --departure-time 2030-05-10T18:57:00-03:00 --arrival-time 2030-05-10T19:57:00-03:00", "time"},
		{"--from A --to B --departure-time tomorrow", "departure_time"},
		{"--from A --to B --mode drive --arrival-time 2030-05-10T19:57:00-03:00", "arrival_time"},
		{"--from A --to B --mode transit --arrival-time 2030-05-10T19:57:00-03:00 --compare drive", "compare"},
		{"--from A --to B --mode bike --avoid-tolls", "avoid"},
	} {
		t.Run(tc.flags, func(t *testing.T) {
			args := append([]string{"directions", "--api-key=x", "--directions-base-url=" + server.URL}, strings.Fields(tc.flags)...)
			var out, diagnostic bytes.Buffer
			if code := Run(args, &out, &diagnostic); code != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "invalid "+tc.field+":") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), diagnostic.String())
			}
		})
	}
}
