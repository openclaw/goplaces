package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunExplicitZeroRejectsBeforeHTTP(t *testing.T) {
	for _, tc := range []struct{ command, field string }{
		{"search coffee --limit=0", "limit"},
		{"autocomplete coffee --limit=0", "limit"},
		{"resolve Seattle --limit=0", "limit"},
		{"nearby --lat=1 --lng=2 --radius=3 --limit=0", "limit"},
		{"route coffee --from=A --to=B --limit=0", "limit"},
		{"route coffee --from=A --to=B --max-waypoints 0", "max_waypoints"},
		{"route coffee --from=A --to=B --radius=0", "radius_m"},
		{"route coffee --from=A --to=B --radius-m 0", "radius_m"},
		{"photo places/a/photos/b --max-width=0 --max-height 200", "max_width_px"},
		{"photo places/a/photos/b --max-width 300 --max-height 0", "max_height_px"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected request to %s", r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			}))
			defer server.Close()
			args := append(strings.Fields(tc.command), "--api-key=owned-test-key", "--base-url="+server.URL, "--routes-base-url="+server.URL)
			var stdout, stderr bytes.Buffer
			code := Run(args, &stdout, &stderr)
			if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.field) {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunLimitDefaultAndBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		flag []string
		want float64
	}{{"omitted", nil, 10}, {"minimum", []string{"--limit=1"}, 1}, {"maximum", []string{"--limit=20"}, 20}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request map[string]any
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
				}
				if request["pageSize"] != tc.want {
					t.Errorf("page size %v, want %v", request["pageSize"], tc.want)
				}
				_, _ = w.Write([]byte(`{"places":[]}`))
			}))
			defer server.Close()
			args := append([]string{"search", "coffee", "--api-key=owned-test-key", "--base-url=" + server.URL}, tc.flag...)
			var stdout, stderr bytes.Buffer
			if code := Run(args, &stdout, &stderr); code != 0 {
				t.Fatalf("exit=%d stderr=%q", code, stderr.String())
			}
		})
	}
}
