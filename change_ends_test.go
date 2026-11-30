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
