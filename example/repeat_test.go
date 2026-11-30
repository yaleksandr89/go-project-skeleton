package example_test

import (
	"testing"

	"github.com/yaleksandr89/go-project-skeleton/example"
)

func TestRepeat(t *testing.T) {
	tests := []struct {
		name  string
		value string
		count int
		want  string
	}{
		{name: "repeat", value: "ab", count: 3, want: "ababab"},
		{name: "zero", value: "a", count: 0, want: ""},
		{name: "upper bound", value: "a", count: 10, want: "aaaaaaaaaa"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := example.Repeat(tt.value, tt.count)
			if err != nil || got != tt.want {
				t.Fatalf("Repeat(%q, %d) = %q, %v; want %q, nil", tt.value, tt.count, got, err, tt.want)
			}
		})
	}
}

func TestRepeatRejectsInvalidCount(t *testing.T) {
	for _, count := range []int{-1, 11} {
		got, err := example.Repeat("a", count)
		if err == nil || got != "" {
			t.Fatalf("Repeat with count %d = %q, %v; want empty result and an error", count, got, err)
		}
	}
}
