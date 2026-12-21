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

func TestRunSearch(t *testing.T) {
	for _, tc := range []struct {
		flags, token string
		size         float64
	}{
		{"", "", 10},
		{"--min-rating=4.2 --limit=5", "token123", 5},
	} {
		t.Run(tc.flags, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != placesSearchPath {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				assertNestedFloat(t, body, tc.size, "pageSize")
				if tc.flags != "" {
					assertNestedFloat(t, body, 4.2, "minRating")
				}
				if tc.token == "" {
					_, _ = w.Write([]byte(`{"places":[{"id":"abc","displayName":{"text":"Cafe"}}]}`))
				} else {
					_, _ = w.Write([]byte(`{"places":[{"id":"abc","displayName":{"text":"Cafe"}}],"nextPageToken":"token123"}`))
				}
			}))
			defer server.Close()
			args := append([]string{"search", "coffee", "--api-key=test-key", "--base-url=" + server.URL}, strings.Fields(tc.flags)...)
			if out := runOK(t, args...); !strings.Contains(out, "Cafe") {
				t.Fatalf("unexpected output: %s", out)
			}
			out := runOK(t, append(args, "--json")...)
			var response goplaces.SearchResponse
			if err := json.Unmarshal([]byte(out), &response); err != nil || len(response.Results) != 1 || response.Results[0].PlaceID != "abc" || response.NextPageToken != tc.token {
				t.Fatalf("unexpected search JSON: %s", out)
			}
		})
	}
}

func TestRunSearchWithFilters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		for field, want := range map[string]any{"textQuery": "coffee best", "includedType": "cafe", "languageCode": "en", "regionCode": "US", "openNow": true, "minRating": 4.2} {
			if body[field] != want {
				t.Errorf("%s = %v, want %v", field, body[field], want)
			}
		}
		assertNestedFloat(t, body, -70, "locationBias", "circle", "center", "longitude")
		_, _ = w.Write([]byte(`{"places":[{"id":"abc"}]}`))
	}))
	defer server.Close()
	out := runOK(t, "search", "coffee", "--api-key", "test-key", "--base-url", server.URL, "--json",
		"--keyword", "best", "--type", "cafe", "--open-now=true", "--min-rating", "4.2", "--price-level", "1",
		"--lat", "40.0", "--lng=-70.0", "--radius-m", "500", "--language", "en", "--region", "US")
	if !strings.Contains(out, `"place_id": "abc"`) {
		t.Fatalf("unexpected search JSON: %s", out)
	}
}

func TestRunSearchSanitizesAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad \x1b]52;c;clipboard\x07\rname\u202E"))
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := Run([]string{
		"search",
		"coffee",
		"--api-key", "test-key",
		"--base-url", server.URL,
	}, &stdout, &stderr)

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d (stdout=%s stderr=%s)", exitCode, stdout.String(), stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
	output := stderr.String()
	for _, unsafe := range []string{"\x1b", "\x07", "\r", "\u202E"} {
		if strings.Contains(output, unsafe) {
			t.Fatalf("stderr contains unsafe terminal text %q: %q", unsafe, output)
		}
	}
	if !strings.Contains(output, "goplaces: api error (400): bad ]52;c;clipboard name") {
		t.Fatalf("missing sanitized error text: %q", output)
	}
}
