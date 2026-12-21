// File util_test.go validates miscellaneous utility helpers.
package ui

import (
	"testing"
	"time"
)

// TestCoarseDuration checks time values render with coarse human strings.
func TestCoarseDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   time.Duration
		want string
	}{
		{name: "just now", in: 2 * time.Second, want: "just now"},
		{name: "seconds rounded", in: 17 * time.Second, want: "15s"},
		{name: "minutes", in: 3 * time.Minute, want: "3m"},
		{name: "hours", in: 4 * time.Hour, want: "4h"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := coarseDuration(tt.in); got != tt.want {
				t.Fatalf("coarseDuration(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
