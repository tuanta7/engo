package otelx

import (
	"fmt"

	"go.uber.org/zap"
)

type (
	Logger = zap.Logger
	Field  = zap.Field
)

var (
	String  = zap.String
	Strings = zap.Strings
	Int     = zap.Int
	Error   = zap.Error
)

func NewLogger() (*Logger, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}
	return logger, nil
}

func NewNopLogger() *Logger {
	return zap.NewNop()
}
