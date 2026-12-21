package places

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
)

const (
	autocompleteFieldMask           = "suggestions.placePrediction.placeId,suggestions.placePrediction.place,suggestions.placePrediction.text,suggestions.placePrediction.structuredFormat,suggestions.placePrediction.types,suggestions.placePrediction.distanceMeters,suggestions.queryPrediction.text,suggestions.queryPrediction.structuredFormat"
	autocompleteSuggestionKindQuery = validationFieldQuery
)

// Autocomplete returns place and query suggestions for an input string.
func (c *Client) Autocomplete(ctx context.Context, req AutocompleteRequest) (AutocompleteResponse, error) {
	req.Limit = cmp.Or(req.Limit, defaultAutocompleteLimit)
	if err := validateAutocompleteRequest(req); err != nil {
		return AutocompleteResponse{}, err
	}

	body := map[string]any{
		"input":                   strings.TrimSpace(req.Input),
		"includeQueryPredictions": true,
	}
	if token := strings.TrimSpace(req.SessionToken); token != "" {
		body["sessionToken"] = token
	}
	setLocale(body, req.Language, req.Region)
	if req.LocationBias != nil {
		body["locationBias"] = circlePayload(req.LocationBias)
	}

	endpoint, err := c.buildURL("/places:autocomplete", nil)
	if err != nil {
		return AutocompleteResponse{}, err
	}
	payload, err := c.doRequest(ctx, http.MethodPost, endpoint, body, autocompleteFieldMask)
	if err != nil {
		return AutocompleteResponse{}, err
	}

	var response autocompleteResponsePayload
	if err := json.Unmarshal(payload, &response); err != nil {
		return AutocompleteResponse{}, fmt.Errorf("goplaces: decode autocomplete response: %w", err)
	}

	suggestions := make([]AutocompleteSuggestion, 0, min(req.Limit, len(response.Suggestions)))
	for _, suggestion := range response.Suggestions {
		mapped, ok := mapAutocompleteSuggestion(suggestion)
		if !ok {
			continue
		}
		suggestions = append(suggestions, mapped)
		if len(suggestions) == req.Limit {
			break
		}
	}

	return AutocompleteResponse{Suggestions: suggestions}, nil
}

type autocompleteResponsePayload struct {
	Suggestions []autocompleteSuggestionPayload `json:"suggestions"`
}

type autocompleteSuggestionPayload struct {
	PlacePrediction *placePredictionPayload `json:"placePrediction,omitempty"`
	QueryPrediction *predictionText         `json:"queryPrediction,omitempty"`
}

type predictionText struct {
	Label            displayNamePayload `json:"text"`
	StructuredFormat struct {
		MainText      displayNamePayload `json:"mainText"`
		SecondaryText displayNamePayload `json:"secondaryText"`
	} `json:"structuredFormat"`
}

type placePredictionPayload struct {
	predictionText
	PlaceID        string   `json:"placeId"`
	Place          string   `json:"place"`
	Types          []string `json:"types"`
	DistanceMeters *int     `json:"distanceMeters"`
}

func mapAutocompleteSuggestion(payload autocompleteSuggestionPayload) (AutocompleteSuggestion, bool) {
	var result AutocompleteSuggestion
	text := payload.QueryPrediction
	if place := payload.PlacePrediction; place != nil {
		result.Kind = "place"
		result.PlaceID = place.PlaceID
		result.Place = place.Place
		result.Types = place.Types
		result.DistanceMeters = place.DistanceMeters
		text = &place.predictionText
	} else if text != nil {
		result.Kind = autocompleteSuggestionKindQuery
	} else {
		return AutocompleteSuggestion{}, false
	}
	result.Text = text.Label.Text
	result.MainText = text.StructuredFormat.MainText.Text
	result.SecondaryText = text.StructuredFormat.SecondaryText.Text
	return result, true
}

func validateAutocompleteRequest(req AutocompleteRequest) error {
	if strings.TrimSpace(req.Input) == "" {
		return ValidationError{Field: "input", Message: validationMessageRequired}
	}
	if req.Limit < 1 || req.Limit > maxAutocompleteLimit {
		return ValidationError{Field: validationFieldLimit, Message: fmt.Sprintf("must be 1-%d", maxAutocompleteLimit)}
	}
	if err := validateAutocompleteLocationBias(req.LocationBias); err != nil {
		return err
	}
	return nil
}

// Autocomplete permits a point bias: unlike nearby restrictions, radius zero is valid.
func validateAutocompleteLocationBias(bias *LocationBias) error {
	if bias == nil {
		return nil
	}
	if math.IsNaN(bias.RadiusM) || bias.RadiusM < 0 || bias.RadiusM > maxCircleRadiusM {
		return ValidationError{Field: "location_bias.radius_m", Message: fmt.Sprintf("must be 0-%d", maxCircleRadiusM)}
	}
	return validateCoordinates(bias.Lat, bias.Lng, "location_bias")
}
