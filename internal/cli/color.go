package cli

import (
	"os"
	"strings"
)

type Color struct{ enabled bool }

func NewColor(enabled bool) Color { return Color{enabled: enabled} }

func (c Color) Bold(value string) string { return c.wrap("1", value) }
func (c Color) Cyan(value string) string { return c.wrap("36", value) }
func (c Color) Dim(value string) string  { return c.wrap("2", value) }

func (c Color) wrap(code, value string) string {
	if !c.enabled {
		return value
	}
	return "\x1b[" + code + "m" + value + "\x1b[0m"
}

func colorEnabled(noColor bool) bool {
	term := strings.TrimSpace(os.Getenv("TERM"))
	return !noColor && os.Getenv("NO_COLOR") == "" && term != "" && term != "dumb"
}
