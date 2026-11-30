package example

import (
	"errors"
	"strings"
)

// Repeat repeats value count times, accepting counts from 0 to 10.
func Repeat(value string, count int) (string, error) {
	if count < 0 || count > 10 {
		return "", errors.New("count must be between 0 and 10")
	}

	return strings.Repeat(value, count), nil
}
