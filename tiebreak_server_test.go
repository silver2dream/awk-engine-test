package rally

import (
	"math"
	"testing"
)

func TestTiebreakServer(t *testing.T) {
	tests := []struct {
		name         string
		pointsPlayed int
		want         string
	}{
		{name: "zero points", pointsPlayed: 0, want: "first"},
		{name: "one point", pointsPlayed: 1, want: "second"},
		{name: "two points", pointsPlayed: 2, want: "second"},
		{name: "three points", pointsPlayed: 3, want: "first"},
		{name: "four points", pointsPlayed: 4, want: "first"},
		{name: "five points", pointsPlayed: 5, want: "second"},
		{name: "six points", pointsPlayed: 6, want: "second"},
		{name: "seven points", pointsPlayed: 7, want: "first"},
		{name: "eight points", pointsPlayed: 8, want: "first"},
		{name: "negative count", pointsPlayed: -1, want: ""},
		{name: "maximum count", pointsPlayed: math.MaxInt, want: "first"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TiebreakServer(tt.pointsPlayed); got != tt.want {
				t.Errorf("TiebreakServer(%d) = %q, want %q", tt.pointsPlayed, got, tt.want)
			}
		})
	}
}
