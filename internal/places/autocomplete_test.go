package places

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAutocompleteSuccess(t *testing.T) {
	var gotRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRequest = readPlacesPost(t, r, "/v1/places:autocomplete", autocompleteFieldMask)
		_, _ = w.Write([]byte(`{
  "suggestions": [
    {
      "placePrediction": {
        "placeId": "place-1",
        "text": {"text": "Coffee Bar"},
        "structuredFormat": {
          "mainText": {"text": "Coffee"},
          "secondaryText": {"text": "Seattle"}
        },
        "types": ["cafe"]
      }
    },
    {
      "queryPrediction": {
        "text": {"text": "coffee beans"},
        "structuredFormat": {
          "mainText": {"text": "coffee beans"},
          "secondaryText": {"text": "query"}
        }
      }
    }
  ]
}`))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", BaseURL: server.URL + "/v1"})
	response, err := client.Autocomplete(context.Background(), AutocompleteRequest{
		Input:        "cof",
		Limit:        5,
		SessionToken: "session",
		Language:     "en",
		Region:       "US",
		LocationBias: &LocationBias{Lat: 1.1, Lng: 2.2, RadiusM: 100},
	})
	if err != nil {
		t.Fatalf("autocomplete error: %v", err)
	}
	if len(response.Suggestions) != 2 {
		t.Fatalf("expected 2 suggestions, got %d", len(response.Suggestions))
	}
	if response.Suggestions[0].Kind != "place" || response.Suggestions[0].PlaceID != "place-1" {
		t.Fatalf("unexpected place suggestion: %#v", response.Suggestions[0])
	}
	if response.Suggestions[1].Kind != "query" || response.Suggestions[1].Text != "coffee beans" {
		t.Fatalf("unexpected query suggestion: %#v", response.Suggestions[1])
	}

	if place := response.Suggestions[0]; place.Text != "Coffee Bar" || place.MainText != "Coffee" || place.SecondaryText != "Seattle" {
		t.Errorf("place: %+v", place)
	}
	if query := response.Suggestions[1]; query.MainText != "coffee beans" || query.SecondaryText != "query" {
		t.Errorf("query: %+v", query)
	}

	if gotRequest["input"] != "cof" {
		t.Fatalf("unexpected input: %#v", gotRequest["input"])
	}
	if gotRequest["sessionToken"] != "session" {
		t.Fatalf("unexpected session token: %#v", gotRequest["sessionToken"])
	}
	if gotRequest["languageCode"] != "en" {
		t.Fatalf("unexpected languageCode: %#v", gotRequest["languageCode"])
	}
	if gotRequest["regionCode"] != "US" {
		t.Fatalf("unexpected regionCode: %#v", gotRequest["regionCode"])
	}
	if gotRequest["includeQueryPredictions"] != true {
		t.Fatalf("expected includeQueryPredictions: %#v", gotRequest["includeQueryPredictions"])
	}
	locationBias, _ := gotRequest["locationBias"].(map[string]any)
	if locationBias["circle"] == nil {
		t.Fatalf("missing location bias circle")
	}
}

func TestAutocompleteLimitTrims(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{
  "suggestions": [
    {},
    {"queryPrediction": {"text": {"text": "a"},"structuredFormat":null}},
    {"queryPrediction": {"text": {"text": "b"}}}
  ]
}`))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", BaseURL: server.URL})
	response, err := client.Autocomplete(context.Background(), AutocompleteRequest{
		Input: "cof",
		Limit: 1,
	})
	if err != nil {
		t.Fatalf("autocomplete error: %v", err)
	}
	if len(response.Suggestions) != 1 || response.Suggestions[0].Text != "a" || response.Suggestions[0].MainText != "" {
		t.Fatalf("unexpected limited suggestions: %+v", response.Suggestions)
	}
}
