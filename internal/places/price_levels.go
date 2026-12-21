package places

import "slices"

var priceLevels = []string{
	"PRICE_LEVEL_FREE",
	"PRICE_LEVEL_INEXPENSIVE",
	"PRICE_LEVEL_MODERATE",
	"PRICE_LEVEL_EXPENSIVE",
	"PRICE_LEVEL_VERY_EXPENSIVE",
}

func mapPriceLevel(value string) *int {
	level := slices.Index(priceLevels, value)
	if level < 0 {
		return nil
	}
	return &level
}
