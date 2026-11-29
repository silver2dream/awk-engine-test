package rally

import "testing"

func TestTiebreakAt(t *testing.T) {
	if TiebreakAt != 6 {
		t.Errorf("TiebreakAt = %d, want 6", TiebreakAt)
	}
}

func TestTiebreakGame(t *testing.T) {
	tests := []struct {
		name           string
		gamesA, gamesB int
		want           bool
	}{
		{name: "tied at six", gamesA: 6, gamesB: 6, want: true},
		{name: "first leads at six", gamesA: 6, gamesB: 5},
		{name: "second leads at six", gamesA: 5, gamesB: 6},
		{name: "first wins tiebreak", gamesA: 7, gamesB: 6},
		{name: "second wins tiebreak", gamesA: 6, gamesB: 7},
		{name: "tied below six", gamesA: 5, gamesB: 5},
		{name: "tied above six", gamesA: 7, gamesB: 7},
		{name: "no games played", gamesA: 0, gamesB: 0},
		{name: "negative game count", gamesA: -1, gamesB: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TiebreakGame(tt.gamesA, tt.gamesB); got != tt.want {
				t.Errorf("TiebreakGame(%d, %d) = %t, want %t", tt.gamesA, tt.gamesB, got, tt.want)
			}
		})
	}
}
