package main

import (
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

func TestParseOptionsIncludesBothDays(t *testing.T) {
	parsed, err := parseOptions([]string{"-symbols", "hpg, FPT", "-resolution", "1H", "-from", "2026-01-01", "-to", "2026-01-02"}, io.Discard)

	require.NoError(t, err)
	require.Equal(t, options{
		symbols:    []string{"HPG", "FPT"},
		resolution: lightspeed.Resolution1Hour,
		from:       time.Date(2026, 1, 1, 0, 0, 0, 0, domain.MarketLocation),
		to:         time.Date(2026, 1, 3, 0, 0, 0, 0, domain.MarketLocation),
	}, parsed)
}

func TestParseOptionsRequiresEveryParameter(t *testing.T) {
	_, err := parseOptions(nil, io.Discard)

	for _, name := range []string{"-symbols", "-resolution", "-from", "-to"} {
		require.ErrorContains(t, err, name)
	}
}

func TestParseOptionsRejectsInvalidInput(t *testing.T) {
	for message, args := range map[string][]string{
		"-symbols is required": {"-from", "2026-01-01"},
		"-from must be a date": {"-symbols", "HPG"},
		"-to must not be":      {"-symbols", "HPG", "-from", "2026-01-02", "-to", "2026-01-01"},
		"invalid resolution":   {"-symbols", "HPG", "-from", "2026-01-01", "-resolution", "2H"},
		"unexpected argument":  {"-symbols", "HPG", "FPT", "-from", "2026-01-01"},
	} {
		_, err := parseOptions(args, io.Discard)
		require.ErrorContains(t, err, message)
	}
}
