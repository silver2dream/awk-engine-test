package rally

import "testing"

func TestBallChange(t *testing.T) {
	tests := []struct {
		name        string
		gamesPlayed int
		want        bool
	}{
		{name: "negative game count", gamesPlayed: -2, want: false},
		{name: "no games played", gamesPlayed: 0, want: false},
		{name: "before first change", gamesPlayed: 6, want: false},
		{name: "first change", gamesPlayed: 7, want: true},
		{name: "after first change", gamesPlayed: 8, want: false},
		{name: "between first and second changes", gamesPlayed: 10, want: false},
		{name: "before second change", gamesPlayed: 15, want: false},
		{name: "second change", gamesPlayed: 16, want: true},
		{name: "third change", gamesPlayed: 25, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BallChange(tt.gamesPlayed); got != tt.want {
				t.Errorf("BallChange(%d) = %t, want %t", tt.gamesPlayed, got, tt.want)
			}
		})
	}
}
