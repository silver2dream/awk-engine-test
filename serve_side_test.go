package rally

import "testing"

func TestServeSide(t *testing.T) {
	tests := []struct {
		name         string
		pointsPlayed int
		want         string
	}{
		{name: "zero points", pointsPlayed: 0, want: "deuce"},
		{name: "one point", pointsPlayed: 1, want: "ad"},
		{name: "two points", pointsPlayed: 2, want: "deuce"},
		{name: "three points", pointsPlayed: 3, want: "ad"},
		{name: "four points", pointsPlayed: 4, want: "deuce"},
		{name: "five points", pointsPlayed: 5, want: "ad"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServeSide(tt.pointsPlayed); got != tt.want {
				t.Errorf("ServeSide(%d) = %q, want %q", tt.pointsPlayed, got, tt.want)
			}
		})
	}
}

func TestIsAdSide(t *testing.T) {
	for points, want := range []bool{false, true, false, true} {
		if got := IsAdSide(points); got != want {
			t.Errorf("IsAdSide(%d) = %v, want %v", points, got, want)
		}
	}
}
