package places

import "strings"

func mapReviews(reviews []reviewPayload) []Review {
	if len(reviews) == 0 {
		return nil
	}
	mapped := make([]Review, 0, len(reviews))
	for _, review := range reviews {
		mapped = append(mapped, Review{
			Name:                           review.Name,
			RelativePublishTimeDescription: review.RelativePublishTimeDescription,
			Text:                           mapLocalizedText(review.Text),
			OriginalText:                   mapLocalizedText(review.OriginalText),
			Rating:                         review.Rating,
			Author:                         mapAuthorAttribution(review.AuthorAttribution),
			PublishTime:                    review.PublishTime,
			FlagContentURI:                 review.FlagContentURI,
			GoogleMapsURI:                  review.GoogleMapsURI,
			VisitDate:                      mapVisitDate(review.VisitDate),
		})
	}
	return mapped
}

func mapPhotos(photos []photoPayload) []Photo {
	if len(photos) == 0 {
		return nil
	}
	mapped := make([]Photo, 0, len(photos))
	for _, photo := range photos {
		mapped = append(mapped, Photo{
			Name:               photo.Name,
			WidthPx:            photo.WidthPx,
			HeightPx:           photo.HeightPx,
			AuthorAttributions: mapAuthorAttributions(photo.AuthorAttributions),
		})
	}
	return mapped
}

func mapLocalizedText(text *localizedTextPayload) *LocalizedText {
	if text == nil || (strings.TrimSpace(text.Text) == "" && strings.TrimSpace(text.LanguageCode) == "") {
		return nil
	}
	return (*LocalizedText)(text)
}

func mapAuthorAttribution(author *authorAttributionPayload) *AuthorAttribution {
	if author == nil || (strings.TrimSpace(author.DisplayName) == "" && strings.TrimSpace(author.URI) == "" && strings.TrimSpace(author.PhotoURI) == "") {
		return nil
	}
	return (*AuthorAttribution)(author)
}

func mapAuthorAttributions(authors []authorAttributionPayload) []AuthorAttribution {
	if len(authors) == 0 {
		return nil
	}
	mapped := make([]AuthorAttribution, 0, len(authors))
	for _, author := range authors {
		mapped = append(mapped, AuthorAttribution(author))
	}
	return mapped
}

func mapVisitDate(date *visitDatePayload) *ReviewVisitDate {
	if date == nil || *date == (visitDatePayload{}) {
		return nil
	}
	return (*ReviewVisitDate)(date)
}

func mapLatLng(loc *location) *LatLng {
	if loc == nil {
		return nil
	}
	return &LatLng{Lat: loc.Latitude, Lng: loc.Longitude}
}

func displayName(name *displayNamePayload) string {
	if name == nil {
		return ""
	}
	return name.Text
}

func openNow(hours *openingHours) *bool {
	if hours == nil {
		return nil
	}
	return hours.OpenNow
}

func weekdayDescriptions(hours *openingHours) []string {
	if hours == nil {
		return nil
	}
	return hours.WeekdayDescriptions
}

func mapPlaceSummaries(places []placeItem) []PlaceSummary {
	results := make([]PlaceSummary, 0, len(places))
	for _, place := range places {
		results = append(results, mapPlaceSummary(place))
	}
	return results
}

func mapPlaceSummary(place placeItem) PlaceSummary {
	return PlaceSummary{
		PlaceID:         place.ID,
		Name:            displayName(place.DisplayName),
		Address:         place.FormattedAddress,
		Location:        mapLatLng(place.Location),
		Rating:          place.Rating,
		UserRatingCount: place.UserRatingCount,
		PriceLevel:      mapPriceLevel(place.PriceLevel),
		Types:           place.Types,
		OpenNow:         openNow(place.CurrentOpeningHours),
		BusinessStatus:  strings.TrimSpace(place.BusinessStatus),
	}
}
