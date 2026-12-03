package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	clihandler "github.com/tuanta7/engo/internal/handler/cli"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

func profileCmd() *cli.Command {
	return &cli.Command{
		Name:  "profile",
		Usage: "manage stored API credentials",
		Commands: []*cli.Command{
			{
				Name:   "show",
				Usage:  "print API credentials",
				Action: showProfile,
			},
			{
				Name:   "save",
				Usage:  "encrypt and save API credentials",
				Action: saveProfile,
			},
		},
	}
}

func showProfile(_ context.Context, _ *cli.Command) error {
	return nil
}

func saveProfile(_ context.Context, _ *cli.Command) error {
	apiKey, err := promptSecret("API key: ")
	if err != nil {
		return err
	}
	apiSecret, err := promptSecret("API secret: ")
	if err != nil {
		return err
	}
	password, err := promptSecret("Password: ")
	if err != nil {
		return err
	}

	if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(apiSecret) == "" {
		return fmt.Errorf("API key and API secret must not be empty")
	}
	if password == "" {
		return fmt.Errorf("profile password must not be empty")
	}

	profile := clihandler.NewProfileHandler()
	if err := profile.SaveCredentials(apiKey, apiSecret, password); err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, "Credentials saved.")
	return nil
}

func promptSecret(prompt string) (string, error) {
	if _, err := fmt.Fprint(os.Stderr, prompt); err != nil {
		return "", err
	}
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read input: %w", err)
	}
	return string(secret), nil
}
