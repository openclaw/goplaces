package cli

import (
	"context"
	"fmt"

	"github.com/steipete/goplaces"
)

type PhotoCmd struct {
	Name        string `arg:"" name:"photo_name" help:"Photo resource name (places/.../photos/...)."`
	MaxWidthPx  *int   `help:"Max width in pixels (1-4800). Required if --max-height is omitted." name:"max-width" placeholder:"INT"`
	MaxHeightPx *int   `help:"Max height in pixels (1-4800). Required if --max-width is omitted." name:"max-height" placeholder:"INT"`
}

func (c *PhotoCmd) Run(app *App) error {
	req := goplaces.PhotoMediaRequest{Name: c.Name}
	if c.MaxWidthPx != nil {
		if *c.MaxWidthPx == 0 {
			return goplaces.ValidationError{Field: "max_width_px", Message: "must be 1-4800"}
		}
		req.MaxWidthPx = *c.MaxWidthPx
	}
	if c.MaxHeightPx != nil {
		if *c.MaxHeightPx == 0 {
			return goplaces.ValidationError{Field: "max_height_px", Message: "must be 1-4800"}
		}
		req.MaxHeightPx = *c.MaxHeightPx
	}

	response, err := app.client.PhotoMedia(context.Background(), req)
	if err != nil {
		return err
	}

	if app.json {
		return writeJSON(app.out, response)
	}

	_, err = fmt.Fprintln(app.out, renderPhoto(app.color, response))
	return err
}
