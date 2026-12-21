package places

import (
	"cmp"
	"context"
	"fmt"
	"strings"
)

const resolveFieldMask = "places.id,places.displayName,places.formattedAddress,places.location,places.types"

// Resolve converts a free-form location string into candidate places.
func (c *Client) Resolve(ctx context.Context, req LocationResolveRequest) (LocationResolveResponse, error) {
	req.Limit = cmp.Or(req.Limit, defaultResolveLimit)
	if err := validateResolveRequest(req); err != nil {
		return LocationResolveResponse{}, err
	}

	body := map[string]any{
		"textQuery": req.LocationText,
		"pageSize":  req.Limit,
	}
	setLocale(body, req.Language, req.Region)

	response, err := c.postPlaces(ctx, textSearchPath, resolveFieldMask, "resolve", body)
	if err != nil {
		return LocationResolveResponse{}, err
	}

	results := make([]ResolvedLocation, 0, len(response.Places))
	for _, place := range response.Places {
		results = append(results, mapResolvedLocation(place))
	}

	return LocationResolveResponse{Results: results}, nil
}

func mapResolvedLocation(place placeItem) ResolvedLocation {
	return ResolvedLocation{
		PlaceID:  place.ID,
		Name:     displayName(place.DisplayName),
		Address:  place.FormattedAddress,
		Location: mapLatLng(place.Location),
		Types:    place.Types,
	}
}

func validateResolveRequest(req LocationResolveRequest) error {
	if strings.TrimSpace(req.LocationText) == "" {
		return ValidationError{Field: "location_text", Message: validationMessageRequired}
	}
	if req.Limit < 1 || req.Limit > maxResolveLimit {
		return ValidationError{Field: validationFieldLimit, Message: fmt.Sprintf("must be 1-%d", maxResolveLimit)}
	}
	return nil
}
