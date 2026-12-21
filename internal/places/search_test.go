package places

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func readPlacesPost(t *testing.T, r *http.Request, path, mask string) map[string]any {
	t.Helper()
	if r.Method != http.MethodPost || r.URL.Path != path {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
	}
	if r.Header.Get("X-Goog-Api-Key") != "test-key" {
		t.Error("unexpected API key header")
	}
	if got := r.Header.Get("X-Goog-FieldMask"); got != mask {
		t.Errorf("field mask = %q, want %q", got, mask)
	}
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("decode body: %v", err)
	}
	return body
}

func TestSearchSuccess(t *testing.T) {
	var gotRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRequest = readPlacesPost(t, r, "/v1/places:searchText", searchFieldMask)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
  "places": [
    {
      "id": "abc",
      "displayName": {"text": "Cafe"},
      "formattedAddress": "123 Street",
      "location": {"latitude": 1.23, "longitude": 4.56},
      "rating": 4.7,
      "userRatingCount": 532,
      "priceLevel": "PRICE_LEVEL_MODERATE",
      "types": ["cafe"],
      "currentOpeningHours": {"openNow": true},
      "businessStatus": "OPERATIONAL"
    }
  ],
  "nextPageToken": "next"
}`))
	}))
	defer server.Close()

	client := NewClient(Options{
		APIKey:  " test-key\n",
		BaseURL: server.URL + "/v1",
		Timeout: time.Second,
	})

	open := true
	minRating := 4.0
	request := SearchRequest{
		Query:     "coffee",
		Limit:     5,
		PageToken: "token",
		Language:  "en",
		Region:    "US",
		Filters: &Filters{
			Keyword:     "best",
			Types:       []string{"cafe"},
			OpenNow:     &open,
			MinRating:   &minRating,
			PriceLevels: []int{2},
		},
		LocationBias: &LocationBias{Lat: 40.0, Lng: -70.0, RadiusM: 500},
	}

	response, err := client.Search(context.Background(), request)
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(response.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(response.Results))
	}
	result := response.Results[0]
	if result.PlaceID != "abc" {
		t.Fatalf("unexpected place id: %s", result.PlaceID)
	}
	if result.Name != "Cafe" {
		t.Fatalf("unexpected name: %s", result.Name)
	}
	if result.PriceLevel == nil || *result.PriceLevel != 2 {
		t.Fatalf("unexpected price level: %#v", result.PriceLevel)
	}
	if result.UserRatingCount == nil || *result.UserRatingCount != 532 {
		t.Fatalf("unexpected user rating count: %#v", result.UserRatingCount)
	}
	if result.OpenNow == nil || *result.OpenNow != true {
		t.Fatalf("unexpected openNow: %#v", result.OpenNow)
	}
	if result.BusinessStatus != "OPERATIONAL" {
		t.Fatalf("unexpected business status: %s", result.BusinessStatus)
	}
	if response.NextPageToken != "next" {
		t.Fatalf("unexpected token: %s", response.NextPageToken)
	}

	if gotRequest["textQuery"] != "coffee best" {
		t.Fatalf("unexpected textQuery: %#v", gotRequest["textQuery"])
	}
	if gotRequest["pageSize"] != float64(5) {
		t.Fatalf("unexpected pageSize: %#v", gotRequest["pageSize"])
	}
	if gotRequest["pageToken"] != "token" {
		t.Fatalf("unexpected pageToken: %#v", gotRequest["pageToken"])
	}
	if gotRequest["languageCode"] != "en" {
		t.Fatalf("unexpected languageCode: %#v", gotRequest["languageCode"])
	}
	if gotRequest["regionCode"] != "US" {
		t.Fatalf("unexpected regionCode: %#v", gotRequest["regionCode"])
	}
}

func TestSearchHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad"))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", BaseURL: server.URL})
	_, err := client.Search(context.Background(), SearchRequest{Query: "coffee"})
	var apiErr *APIError
	if err == nil || !errors.As(err, &apiErr) {
		t.Fatalf("expected api error, got %v", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", apiErr.StatusCode)
	}
}

func TestSearchInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	defer server.Close()

	client := NewClient(Options{APIKey: "test-key", BaseURL: server.URL})
	_, err := client.Search(context.Background(), SearchRequest{Query: "coffee"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSearchPriceLevelMappings(t *testing.T) {
	request := SearchRequest{Query: "coffee", Filters: &Filters{}}
	if _, ok := buildSearchBody(request)["priceLevels"]; ok {
		t.Fatal("unexpected priceLevels for empty filter")
	}
	request.Filters.PriceLevels = []int{0, 1, 2, 3, 4, 0}
	want := []string{"PRICE_LEVEL_FREE", "PRICE_LEVEL_INEXPENSIVE", "PRICE_LEVEL_MODERATE", "PRICE_LEVEL_EXPENSIVE", "PRICE_LEVEL_VERY_EXPENSIVE", "PRICE_LEVEL_FREE"}
	levels, _ := buildSearchBody(request)["priceLevels"].([]string)
	if !slices.Equal(levels, want) {
		t.Fatalf("price levels: %v", levels)
	}
	for i, level := range want {
		if got := mapPriceLevel(level); got == nil || *got != request.Filters.PriceLevels[i] {
			t.Errorf("incorrect mapping for %s", level)
		}
	}
}

func TestSearchAllowsFreePriceLevelFilter(t *testing.T) {
	err := validateSearchRequest(SearchRequest{
		Query:   "coffee",
		Limit:   1,
		Filters: &Filters{PriceLevels: []int{0}},
	})
	if err != nil {
		t.Fatalf("expected free price level to be valid, got %v", err)
	}
}

func TestSearchRejectsInvalidPriceLevelFilter(t *testing.T) {
	for _, level := range []int{-1, 5, 9} {
		_, err := NewClient(Options{}).Search(t.Context(), SearchRequest{Query: "coffee", Filters: &Filters{PriceLevels: []int{level}}})
		var validationErr ValidationError
		if !errors.As(err, &validationErr) || validationErr.Field != "filters.price_levels" {
			t.Errorf("price %d: %v", level, err)
		}
	}
}
