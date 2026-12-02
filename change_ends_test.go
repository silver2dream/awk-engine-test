package rally

import "testing"

func TestChangeEnds(t *testing.T) {
	tests := []struct {
		name        string
		gamesPlayed int
		want        bool
	}{
		{name: "first game", gamesPlayed: 1, want: true},
		{name: "second game", gamesPlayed: 2, want: false},
		{name: "third game", gamesPlayed: 3, want: true},
		{name: "fourth game", gamesPlayed: 4, want: false},
		{name: "fifth game", gamesPlayed: 5, want: true},
		{name: "no games played", gamesPlayed: 0, want: false},
		{name: "negative game count", gamesPlayed: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ChangeEnds(tt.gamesPlayed); got != tt.want {
				t.Errorf("ChangeEnds(%d) = %t, want %t", tt.gamesPlayed, got, tt.want)
			}
		})
	}
}

func TestGamesToChange(t *testing.T) {
	for games, want := range []int{1, 2, 1, 2} {
		if got := GamesToChange(games); got != want {
			t.Errorf("GamesToChange(%d) = %d, want %d", games, got, want)
		}
	}
}

func TestEndsAfterSet(t *testing.T) {
	tests := []struct {
		name       string
		gamesInSet int
		want       bool
	}{
		{name: "seven games", gamesInSet: 7, want: true},
		{name: "nine games", gamesInSet: 9, want: true},
		{name: "thirteen games", gamesInSet: 13, want: true},
		{name: "six games", gamesInSet: 6, want: false},
		{name: "eight games", gamesInSet: 8, want: false},
		{name: "ten games", gamesInSet: 10, want: false},
		{name: "zero games", gamesInSet: 0, want: false},
		{name: "negative odd count", gamesInSet: -1, want: false},
		{name: "negative even count", gamesInSet: -2, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EndsAfterSet(tt.gamesInSet); got != tt.want {
				t.Errorf("EndsAfterSet(%d) = %t, want %t", tt.gamesInSet, got, tt.want)
			}
		})
	}
}
