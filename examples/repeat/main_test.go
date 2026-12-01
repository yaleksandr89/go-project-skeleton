package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name           string
		args           []string
		code           int
		stdout, stderr string
	}{
		{"three", []string{"Hi", "3"}, 0, "HiHiHi\n", ""},
		{"nine", []string{"Hi", "9"}, 0, "HiHiHiHiHiHiHiHiHi\n", ""},
		{"zero", []string{"Hi", "0"}, 0, "\n", ""},
		{"ten", []string{"文 ", "10"}, 0, "文 文 文 文 文 文 文 文 文 文 \n", ""},
		{"empty", []string{"", "3"}, 0, "\n", ""},
		{"above-range", []string{"Hi", "99"}, 1, "", "Error: count must be between 0 and 10\n"},
		{"negative", []string{"Hi", "-1"}, 1, "", "Error: count must be between 0 and 10\n"},
		{"not-integer", []string{"Hi", "abc"}, 1, "", "Error: count must be an integer\n"},
		{"overflow", []string{"Hi", "99999999999999999999999999999"}, 1, "", "Error: count must be an integer\n"},
		{"no-args", nil, 1, "", "Usage: repeat <value> <count>\n"},
		{"missing-count", []string{"Hi"}, 1, "", "Usage: repeat <value> <count>\n"},
		{"extra-arg", []string{"Hi", "3", "extra"}, 1, "", "Usage: repeat <value> <count>\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.code || stdout.String() != tc.stdout || stderr.String() != tc.stderr {
				t.Fatalf("got (%d, %q, %q); want (%d, %q, %q)", code, stdout.String(), stderr.String(), tc.code, tc.stdout, tc.stderr)
			}
		})
	}
}
