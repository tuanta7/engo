package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

type options struct {
	symbols    []string
	resolution lightspeed.Resolution
	from       time.Time
	to         time.Time // exclusive
}

func parseOptions(args []string, output io.Writer) (options, error) {
	flags := flag.NewFlagSet("backfill", flag.ContinueOnError)
	flags.SetOutput(output)
	symbols := flags.String("symbols", "", "comma-separated symbols, such as HPG,FPT (required)")
	resolution := flags.String("resolution", "", fmt.Sprintf("one of %v (required)", lightspeed.Resolutions))
	from := flags.String("from", "", "first day in Vietnam time, such as 2026-01-31 (required)")
	to := flags.String("to", "", "last day in Vietnam time, included (required)")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	var parsed options
	for symbol := range strings.SplitSeq(*symbols, ",") {
		if symbol = strings.ToUpper(strings.TrimSpace(symbol)); symbol != "" {
			parsed.symbols = append(parsed.symbols, symbol)
		}
	}
	var errs []error
	if len(parsed.symbols) == 0 {
		errs = append(errs, errors.New("-symbols is required"))
	}
	var err error
	if parsed.resolution, err = lightspeed.ParseResolution(*resolution); err != nil {
		errs = append(errs, fmt.Errorf("-resolution: %w", err))
	}
	firstDay, fromErr := parseDay("-from", *from)
	lastDay, toErr := parseDay("-to", *to)
	errs = append(errs, fromErr, toErr)
	if fromErr == nil && toErr == nil && lastDay.Before(firstDay) {
		errs = append(errs, errors.New("-to must not be before -from"))
	}
	parsed.from, parsed.to = firstDay, lastDay.AddDate(0, 0, 1)
	return parsed, errors.Join(errs...)
}

func parseDay(name, day string) (time.Time, error) {
	t, err := time.ParseInLocation(time.DateOnly, day, domain.MarketLocation)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be a date such as 2026-01-31", name)
	}
	return t, nil
}
