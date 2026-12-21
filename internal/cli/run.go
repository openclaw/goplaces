package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/alecthomas/kong"

	"github.com/steipete/goplaces"
)

const locationCoordinatesRequired = "lat, lng, radius required"

type App struct {
	client *goplaces.Client
	out    io.Writer
	json   bool
	color  Color
}

func Run(args []string, stdout, stderr io.Writer) int {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}

	root := Root{}
	parser, err := kong.New(
		&root,
		kong.Name("goplaces"),
		kong.Description("Search and resolve places via the Google Places API (New)."),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true, Summary: true}),
		kong.WithHyphenPrefixedParameters(true),
		kong.Writers(stdout, stderr),
		kong.Exit(func(code int) { panic(&exitSignal{code: code}) }),
		kong.Vars{"version": currentVersion()},
	)
	if err != nil {
		writeError(stderr, err.Error())
		return 1
	}

	ctx, exit, err := parseWithExit(parser, args)
	if exit != nil {
		return exit.code
	}
	if err != nil {
		if parseErr, ok := err.(*kong.ParseError); ok {
			parser.Stdout = stderr
			_ = parseErr.Context.PrintUsage(true)
			writeError(stderr, parseErr.Error())
			return parseErr.ExitCode()
		}
		writeError(stderr, err.Error())
		return 2
	}
	if err := root.Global.loadAPIKeyFile(ctx); err != nil {
		writeError(stderr, err.Error())
		return 2
	}

	client := goplaces.NewClient(goplaces.Options{
		APIKey:            root.Global.APIKey,
		BaseURL:           root.Global.BaseURL,
		RoutesBaseURL:     root.Global.RoutesBaseURL,
		DirectionsBaseURL: root.Global.DirectionsBaseURL,
		Timeout:           root.Global.Timeout,
	})

	app := &App{
		client: client,
		out:    stdout,
		json:   root.Global.JSON,
		color:  NewColor(colorEnabled(root.Global.NoColor || root.Global.JSON)),
	}

	ctx.Bind(app)
	return handleError(stderr, ctx.Run())
}

type exitSignal struct{ code int }

func parseWithExit(parser *kong.Kong, args []string) (ctx *kong.Context, exit *exitSignal, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			signal, ok := recovered.(*exitSignal)
			if !ok {
				panic(recovered)
			}
			exit = signal
		}
	}()
	ctx, err = parser.Parse(args)
	return ctx, nil, err
}

func writeJSON(writer io.Writer, value any) error {
	payload, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	_, err = writer.Write(append(payload, '\n'))
	return err
}

func handleError(writer io.Writer, err error) int {
	if err == nil {
		return 0
	}
	var validation goplaces.ValidationError
	if errors.As(err, &validation) {
		writeError(writer, validation.Error())
		return 2
	}
	if errors.Is(err, goplaces.ErrMissingAPIKey) {
		writeError(writer, err.Error())
		return 2
	}
	writeError(writer, err.Error())
	return 1
}

func writeError(writer io.Writer, message string) {
	_, _ = fmt.Fprintln(writer, sanitizeTerminalErrorText(message))
}
