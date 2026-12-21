package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/steipete/goplaces"
)

func TestRunAutocomplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/places:autocomplete" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"suggestions":[{"placePrediction":{"placeId":"abc","text":{"text":"Cafe"}}}]}`))
	}))
	defer server.Close()
	t.Setenv("GOOGLE_PLACES_API_KEY", "test-key")
	t.Setenv("GOOGLE_PLACES_BASE_URL", server.URL)
	if out := runOK(t, "autocomplete", "cof"); !strings.Contains(out, "Cafe") {
		t.Fatalf("unexpected output: %s", out)
	}
	out := runOK(t, "autocomplete", "cof", "--json")
	var result []goplaces.AutocompleteSuggestion
	if err := json.Unmarshal([]byte(out), &result); err != nil || len(result) != 1 || result[0].PlaceID != "abc" {
		t.Fatalf("unexpected suggestions: %s", out)
	}
}
