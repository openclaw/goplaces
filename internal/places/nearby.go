package places

import (
	"cmp"
	"context"
	"fmt"
)

const maxNearbyTypes = 50

const nearbyFieldMask = "places.id,places.displayName,places.formattedAddress,places.location,places.rating,places.userRatingCount,places.priceLevel,places.types,places.currentOpeningHours,places.businessStatus"

// NearbySearch performs a nearby search around a location restriction.
func (c *Client) NearbySearch(ctx context.Context, req NearbySearchRequest) (NearbySearchResponse, error) {
	req.Limit = cmp.Or(req.Limit, defaultNearbyLimit)
	if err := validateNearbyRequest(req); err != nil {
		return NearbySearchResponse{}, err
	}

	body := map[string]any{
		"locationRestriction": circlePayload(req.LocationRestriction),
		"maxResultCount":      req.Limit,
	}
	setLocale(body, req.Language, req.Region)
	if len(req.IncludedTypes) > 0 {
		body["includedTypes"] = req.IncludedTypes
	}
	if len(req.ExcludedTypes) > 0 {
		body["excludedTypes"] = req.ExcludedTypes
	}

	response, err := c.postPlaces(ctx, "/places:searchNearby", nearbyFieldMask, "nearby", body)
	if err != nil {
		return NearbySearchResponse{}, err
	}
	return NearbySearchResponse{Results: mapPlaceSummaries(response.Places), NextPageToken: response.NextPageToken}, nil
}

func validateNearbyRequest(req NearbySearchRequest) error {
	if req.LocationRestriction == nil {
		return ValidationError{Field: "location_restriction", Message: validationMessageRequired}
	}
	if err := validateCircle(req.LocationRestriction, "location_restriction"); err != nil {
		return err
	}
	if req.Limit < 1 || req.Limit > maxNearbyLimit {
		return ValidationError{Field: validationFieldLimit, Message: fmt.Sprintf("must be 1-%d", maxNearbyLimit)}
	}
	if len(req.IncludedTypes) > maxNearbyTypes {
		return ValidationError{Field: "included_types", Message: fmt.Sprintf("must contain at most %d types", maxNearbyTypes)}
	}
	if len(req.ExcludedTypes) > maxNearbyTypes {
		return ValidationError{Field: "excluded_types", Message: fmt.Sprintf("must contain at most %d types", maxNearbyTypes)}
	}
	included := make(map[string]struct{}, len(req.IncludedTypes))
	for _, placeType := range req.IncludedTypes {
		included[placeType] = struct{}{}
	}
	for _, placeType := range req.ExcludedTypes {
		if _, exists := included[placeType]; exists {
			return ValidationError{Field: "excluded_types", Message: "must not overlap included_types"}
		}
	}
	return nil
}
