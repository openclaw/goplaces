package places

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"strings"
)

const searchFieldMask = nearbyFieldMask + ",nextPageToken"

func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	req.Limit = cmp.Or(req.Limit, defaultSearchLimit)
	if err := validateSearchRequest(req); err != nil {
		return SearchResponse{}, err
	}

	response, err := c.postPlaces(ctx, textSearchPath, searchFieldMask, "search", buildSearchBody(req))
	if err != nil {
		return SearchResponse{}, err
	}
	return SearchResponse{Results: mapPlaceSummaries(response.Places), NextPageToken: response.NextPageToken}, nil
}

func buildSearchBody(req SearchRequest) map[string]any {
	textQuery := req.Query
	if req.Filters != nil && strings.TrimSpace(req.Filters.Keyword) != "" {
		textQuery = strings.TrimSpace(textQuery + " " + req.Filters.Keyword)
	}

	body := map[string]any{
		"textQuery": textQuery,
		"pageSize":  req.Limit,
	}
	setLocale(body, req.Language, req.Region)

	if req.PageToken != "" {
		body["pageToken"] = req.PageToken
	}

	if req.LocationBias != nil {
		body["locationBias"] = circlePayload(req.LocationBias)
	}

	if req.Filters != nil {
		filters := req.Filters
		if len(filters.Types) > 0 {
			body["includedType"] = filters.Types[0]
		}
		if filters.OpenNow != nil {
			body["openNow"] = *filters.OpenNow
		}
		if filters.MinRating != nil {
			body["minRating"] = *filters.MinRating
		}
		if len(filters.PriceLevels) > 0 {
			levels := make([]string, len(filters.PriceLevels))
			for i, level := range filters.PriceLevels {
				levels[i] = priceLevels[level]
			}
			body["priceLevels"] = levels
		}
	}
	return body
}

func validateSearchRequest(req SearchRequest) error {
	if strings.TrimSpace(req.Query) == "" {
		return ValidationError{Field: validationFieldQuery, Message: validationMessageRequired}
	}
	if req.Limit < 1 || req.Limit > maxSearchLimit {
		return ValidationError{Field: validationFieldLimit, Message: fmt.Sprintf("must be 1-%d", maxSearchLimit)}
	}

	if req.Filters != nil {
		if req.Filters.MinRating != nil {
			if math.IsNaN(*req.Filters.MinRating) || *req.Filters.MinRating < 0 || *req.Filters.MinRating > 5 {
				return ValidationError{Field: "filters.min_rating", Message: "must be 0-5"}
			}
		}
		for _, level := range req.Filters.PriceLevels {
			if level < 0 || level >= len(priceLevels) {
				return ValidationError{Field: "filters.price_levels", Message: "must be 0-4"}
			}
		}
	}

	if err := validateLocationBias(req.LocationBias); err != nil {
		return err
	}

	return nil
}
