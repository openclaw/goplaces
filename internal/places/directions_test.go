package places

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDirectionsRequestPlaceID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload := readPlacesPost(t, r, routesPath, directionsFieldMask)
		if payload["travelMode"] != travelModeWalk {
			t.Errorf("unexpected travel mode: %#v", payload["travelMode"])
		}
		if payload["units"] != "METRIC" {
			t.Errorf("unexpected units: %#v", payload["units"])
		}
		origin, ok := payload["origin"].(map[string]any)
		if !ok || origin["placeId"] != "from" {
			t.Errorf("unexpected origin payload: %#v", payload["origin"])
		}
		destination, ok := payload["destination"].(map[string]any)
		if !ok || destination["placeId"] != "to" {
			t.Errorf("unexpected destination payload: %#v", payload["destination"])
		}

		_, _ = w.Write([]byte(`{
  "routes": [{
    "description": "Main",
    "warnings": ["test"],
    "legs": [{
      "distanceMeters": 1000,
      "duration": "600s",
      "localizedValues": {
        "distance": {"text": "1 km"},
        "duration": {"text": "10 mins"}
      },
      "steps": [{
        "distanceMeters": 200,
        "staticDuration": "120s",
        "localizedValues": {
          "distance": {"text": "0.2 km"},
          "staticDuration": {"text": "2 mins"}
        },
        "travelMode": "WALK",
        "navigationInstruction": {
          "instructions": "Head north",
          "maneuver": "TURN_LEFT"
        }
      }]
    }]
  }]
}`))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", DirectionsBaseURL: server.URL})
	response, err := client.Directions(context.Background(), DirectionsRequest{
		FromPlaceID: "from",
		ToPlaceID:   "to",
		Mode:        "walk",
	})
	if err != nil {
		t.Fatalf("Directions error: %v", err)
	}
	if response.DistanceMeters != 1000 {
		t.Fatalf("unexpected distance: %d", response.DistanceMeters)
	}
	if response.DurationSeconds != 600 {
		t.Fatalf("unexpected duration seconds: %d", response.DurationSeconds)
	}
	if response.StartAddress != "place_id:from" || response.EndAddress != "place_id:to" {
		t.Fatalf("unexpected start/end labels: %q -> %q", response.StartAddress, response.EndAddress)
	}
	if len(response.Steps) != 1 || response.Steps[0].Instruction != "Head north" {
		t.Fatalf("unexpected steps: %#v", response.Steps)
	}
	if response.Steps[0].Maneuver != "TURN_LEFT" {
		t.Fatalf("unexpected step maneuver: %#v", response.Steps[0])
	}
	if response.Mode != "WALKING" {
		t.Fatalf("unexpected mode: %s", response.Mode)
	}
}

func TestDirectionsModeValidation(t *testing.T) {
	if NormalizeDirectionsMode("plane") != "" {
		t.Fatalf("expected empty normalization")
	}
	req := DirectionsRequest{From: "A", To: "B", Mode: "plane"}
	if err := validateDirectionsRequest(applyDirectionsDefaults(req)); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestDirectionsUnitsValidation(t *testing.T) {
	req := DirectionsRequest{From: "A", To: "B", Units: "fathoms"}
	if err := validateDirectionsRequest(applyDirectionsDefaults(req)); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestDirectionsRouteModifiersRequireDrive(t *testing.T) {
	req := DirectionsRequest{From: "A", To: "B", Mode: "walk", AvoidTolls: true}
	err := validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "route_modifiers") {
		t.Fatalf("expected route modifier validation error, got %v", err)
	}
}

func TestDirectionsTimeValidation(t *testing.T) {
	req := DirectionsRequest{
		From:          "A",
		To:            "B",
		DepartureTime: "2030-05-10T18:57:00-03:00",
		ArrivalTime:   "2030-05-10T19:57:00-03:00",
	}
	err := validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "time") {
		t.Fatalf("expected mutually exclusive time validation error, got %v", err)
	}

	req = DirectionsRequest{From: "A", To: "B", DepartureTime: "tomorrow"}
	err = validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "departure_time") {
		t.Fatalf("expected departure time validation error, got %v", err)
	}

	req = DirectionsRequest{From: "A", To: "B", Mode: "drive", ArrivalTime: "2030-05-10T19:57:00-03:00"}
	err = validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "arrival_time") {
		t.Fatalf("expected arrival time mode validation error, got %v", err)
	}

	req = DirectionsRequest{From: "A", To: "B", Mode: "transit", ArrivalTime: "tomorrow"}
	err = validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "arrival_time") {
		t.Fatalf("expected arrival time format validation error, got %v", err)
	}
}

func TestDirectionsLocationValidation(t *testing.T) {
	req := DirectionsRequest{FromPlaceID: "a", From: "b", To: "c"}
	if err := validateDirectionsRequest(applyDirectionsDefaults(req)); err == nil {
		t.Fatalf("expected validation error for multiple origin inputs")
	}
}

func TestNormalizeDirectionsModeAliases(t *testing.T) {
	cases := map[string]string{
		"walk":      directionsModeWalk,
		"walking":   directionsModeWalk,
		"drive":     DirectionsModeDrive,
		"driving":   DirectionsModeDrive,
		"bike":      directionsModeBicycle,
		"bicycle":   directionsModeBicycle,
		"bicycling": directionsModeBicycle,
		"transit":   directionsModeTransit,
	}
	for input, want := range cases {
		if got := NormalizeDirectionsMode(input); got != want {
			t.Fatalf("NormalizeDirectionsMode(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDirectionsLocationLabelVariants(t *testing.T) {
	if got := directionsLocationLabel("pid", nil, ""); got != "place_id:pid" {
		t.Fatalf("unexpected place id label: %q", got)
	}
	if got := directionsLocationLabel("", &LatLng{Lat: 1.23, Lng: 4.56}, ""); got != "1.230000,4.560000" {
		t.Fatalf("unexpected lat/lng label: %q", got)
	}
	if got := directionsLocationLabel("", nil, "Seattle"); got != "Seattle" {
		t.Fatalf("unexpected text label: %q", got)
	}
}

func TestDirectionsEndpointCompatibility(t *testing.T) {
	if got := routesEndpoint("https://routes.googleapis.com"); got != "https://routes.googleapis.com"+routesPath {
		t.Fatalf("unexpected endpoint: %s", got)
	}
	full := "https://routes.googleapis.com" + routesPath
	if got := routesEndpoint(full); got != full {
		t.Fatalf("unexpected full endpoint handling: %s", got)
	}
}

func TestParseDurationSeconds(t *testing.T) {
	if got := parseDurationSeconds("600s"); got != 600 {
		t.Fatalf("unexpected parsed duration: %d", got)
	}
	if got := parseDurationSeconds("not-a-duration"); got != 0 {
		t.Fatalf("unexpected parsed invalid duration: %d", got)
	}
}

func TestDirectionsHTTPErrorWithEmptyBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", DirectionsBaseURL: server.URL})
	_, err := client.Directions(context.Background(), DirectionsRequest{From: "A", To: "B"})
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got: %v", err)
	}
	if apiErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("unexpected status: %d", apiErr.StatusCode)
	}
}

func TestDirectionsNoRoutesReturned(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"routes":[]}`))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", DirectionsBaseURL: server.URL})
	_, err := client.Directions(context.Background(), DirectionsRequest{From: "A", To: "B"})
	if err == nil || !strings.Contains(err.Error(), "no directions returned") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDirectionsEmptyBodySuccessStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", DirectionsBaseURL: server.URL})
	_, err := client.Directions(context.Background(), DirectionsRequest{From: "A", To: "B"})
	if err == nil || !strings.Contains(err.Error(), "empty response") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDirectionsRequestOptions(t *testing.T) {
	const departure = "2030-05-10T18:57:00-03:00"
	const arrival = "2030-05-10T19:57:00-03:00"
	for _, tc := range []struct {
		name    string
		request DirectionsRequest
		want    map[string]string
	}{
		{"locale", DirectionsRequest{Mode: "drive", Language: "en-US", Region: "US", Units: "imperial"}, map[string]string{"travelMode": "DRIVE", "languageCode": "en-US", "regionCode": "US", "units": "IMPERIAL"}},
		{"modifiers", DirectionsRequest{Mode: "drive", AvoidTolls: true, AvoidHighways: true, AvoidFerries: true}, map[string]string{"travelMode": "DRIVE"}},
		{"departure", DirectionsRequest{Mode: "drive", DepartureTime: departure}, map[string]string{"departureTime": departure, "routingPreference": "TRAFFIC_AWARE"}},
		{"arrival", DirectionsRequest{Mode: "transit", ArrivalTime: arrival}, map[string]string{"arrivalTime": arrival, "travelMode": "TRANSIT"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := readPlacesPost(t, r, routesPath, directionsFieldMask)
				for key, want := range tc.want {
					if body[key] != want {
						t.Errorf("%s = %v, want %s", key, body[key], want)
					}
				}
				if _, ok := body["routingPreference"]; ok && tc.request.DepartureTime == "" {
					t.Errorf("unexpected routing preference: %v", body)
				}
				modifiers, ok := body["routeModifiers"].(map[string]any)
				if tc.request.AvoidTolls {
					if modifiers["avoidTolls"] != true || modifiers["avoidHighways"] != true || modifiers["avoidFerries"] != true {
						t.Errorf("unexpected modifiers: %v", body)
					}
				} else if ok {
					t.Errorf("unexpected route modifiers: %v", body)
				}
				_, _ = w.Write([]byte(`{"routes":[{"legs":[{"distanceMeters":1609,"duration":"300s"}]}]}`))
			}))
			defer server.Close()
			client := NewClient(Options{APIKey: "test-key", DirectionsBaseURL: server.URL})
			req := tc.request
			req.From, req.To = "Seattle", "Portland"
			response, err := client.Directions(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if response.DepartureTime != req.DepartureTime || response.ArrivalTime != req.ArrivalTime {
				t.Errorf("unexpected response times: %+v", response)
			}
		})
	}
}

func TestDirectionsLocationBoundsValidation(t *testing.T) {
	req := DirectionsRequest{
		FromLocation: &LatLng{Lat: 91, Lng: 0},
		To:           "B",
	}
	err := validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "from.lat") {
		t.Fatalf("unexpected error for latitude: %v", err)
	}

	req = DirectionsRequest{
		From:       "A",
		ToLocation: &LatLng{Lat: 0, Lng: 181},
	}
	err = validateDirectionsRequest(applyDirectionsDefaults(req))
	if err == nil || !strings.Contains(err.Error(), "to.lng") {
		t.Fatalf("unexpected error for longitude: %v", err)
	}
}
