package places

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const textSearchPath = "/places:searchText"

func (c *Client) postPlaces(ctx context.Context, path, mask, operation string, body map[string]any) (searchResponse, error) {
	endpoint, err := c.buildURL(path, nil)
	if err != nil {
		return searchResponse{}, err
	}
	payload, err := c.doRequest(ctx, http.MethodPost, endpoint, body, mask)
	if err != nil {
		return searchResponse{}, err
	}
	var response searchResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return searchResponse{}, fmt.Errorf("goplaces: decode %s response: %w", operation, err)
	}
	return response, nil
}

func circlePayload(bias *LocationBias) map[string]any {
	return map[string]any{
		"circle": map[string]any{
			"center": map[string]any{
				"latitude":  bias.Lat,
				"longitude": bias.Lng,
			},
			"radius": bias.RadiusM,
		},
	}
}

func setLocale(body map[string]any, language, region string) {
	if language = strings.TrimSpace(language); language != "" {
		body["languageCode"] = language
	}
	if region = strings.TrimSpace(region); region != "" {
		body["regionCode"] = region
	}
}
