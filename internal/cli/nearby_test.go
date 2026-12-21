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

func TestRunNearby(t *testing.T) {
	for _, flags := range []string{"--lat 1 --lng 2 --radius-m 3", "--lat=1 --lng=2 --radius-m=3 --type=cafe --exclude-type=bar --limit=5"} {
		t.Run(flags, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != placesNearbyPath {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				var body struct {
					Included []string `json:"includedTypes"`
					Excluded []string `json:"excludedTypes"`
					Limit    int      `json:"maxResultCount"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if strings.Contains(flags, "--type=") && (body.Limit != 5 || strings.Join(body.Included, ",") != "cafe" || strings.Join(body.Excluded, ",") != "bar") {
					t.Errorf("unexpected request: %+v", body)
				}
				_, _ = w.Write([]byte(`{"places":[{"id":"abc","displayName":{"text":"Cafe"}}],"nextPageToken":"nearby-token"}`))
			}))
			defer server.Close()
			args := append([]string{"nearby", "--api-key=test-key", "--base-url=" + server.URL}, strings.Fields(flags)...)
			if out := runOK(t, args...); !strings.Contains(out, "Cafe") {
				t.Fatalf("unexpected output: %s", out)
			}
			out := runOK(t, append(args, "--json")...)
			var response goplaces.NearbySearchResponse
			if err := json.Unmarshal([]byte(out), &response); err != nil || len(response.Results) != 1 || response.Results[0].PlaceID != "abc" || response.NextPageToken != "nearby-token" {
				t.Fatalf("unexpected nearby JSON: %s", out)
			}
		})
	}
}

func TestRunNearbyLocationRestrictionError(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := Run([]string{"nearby", "--lat", "1", "--api-key", "x"}, &stdout, &stderr)
	if exitCode != 2 {
		t.Fatalf("expected validation error exit code 2, got %d", exitCode)
	}
}
