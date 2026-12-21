package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunPhoto(t *testing.T) {
	for _, tc := range []struct{ flag, width, height string }{
		{"--max-width 800", "800", ""},
		{"--max-height=400", "", "400"},
		{"--max-width=4800 --max-height 1", "4800", "1"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				if r.URL.Path != "/places/place-1/photos/photo-1/media" || query.Get("maxWidthPx") != tc.width || query.Get("maxHeightPx") != tc.height {
					t.Errorf("unexpected photo URL %s", r.URL)
				}
				_, _ = w.Write([]byte(`{"photoUri":"https://example.com/photo.jpg"}`))
			}))
			defer server.Close()
			args := append([]string{"photo", "places/place-1/photos/photo-1", "--api-key", "test-key", "--base-url", server.URL}, strings.Fields(tc.flag)...)
			if out := runOK(t, args...); !strings.Contains(out, "photo.jpg") {
				t.Fatalf("unexpected output: %s", out)
			}
			var result struct {
				URI string `json:"photo_uri"`
			}
			out := runOK(t, append(args, "--json")...)
			if err := json.Unmarshal([]byte(out), &result); err != nil || result.URI != "https://example.com/photo.jpg" {
				t.Fatalf("unexpected photo JSON: %s", out)
			}
		})
	}
}
