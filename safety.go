package goqb

import (
	"fmt"
	"regexp"
)

// identifierRegex validates table and column names to prevent SQL injection.
// Only alphanumeric characters, underscores, and dots (for qualified names) are allowed.
var identifierRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.]*$`)

// ValidateIdentifier checks if a string is a safe SQL identifier.
// Returns ErrUnsafeIdentifier if the identifier contains unsafe characters.
func ValidateIdentifier(name string) error {
	if !identifierRegex.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrUnsafeIdentifier, name)
	}
	return nil
}

// IsSafeIdentifier returns true if the name is a safe SQL identifier.
func IsSafeIdentifier(name string) bool {
	return identifierRegex.MatchString(name)
}
