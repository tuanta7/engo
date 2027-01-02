package strategy

import (
	"fmt"
	"strings"
)

// FieldError points at the part of the definition that is wrong.
type FieldError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type ValidationError []FieldError

func (e ValidationError) Error() string {
	messages := make([]string, len(e))
	for i, field := range e {
		messages[i] = field.Path + ": " + field.Message
	}
	return strings.Join(messages, "; ")
}

func (e *ValidationError) add(path, format string, args ...any) {
	*e = append(*e, FieldError{Path: path, Message: fmt.Sprintf(format, args...)})
}
