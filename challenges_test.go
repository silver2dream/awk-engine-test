package rally

import "testing"

func TestChallengesLeft(t *testing.T) {
	tests := []struct {
		name     string
		used     int
		tiebreak bool
		want     int
	}{
		{name: "set allowance", want: 3},
		{name: "tiebreak allowance", tiebreak: true, want: 4},
		{name: "set usage", used: 1, want: 2},
		{name: "tiebreak usage", used: 3, tiebreak: true, want: 1},
		{name: "set exhausted", used: 3, want: 0},
		{name: "tiebreak exhausted", used: 4, tiebreak: true, want: 0},
		{name: "set over limit", used: 5, want: 0},
		{name: "tiebreak over limit", used: 5, tiebreak: true, want: 0},
		{name: "negative set usage", used: -1, want: 3},
		{name: "negative tiebreak usage", used: -1, tiebreak: true, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ChallengesLeft(tt.used, tt.tiebreak); got != tt.want {
				t.Errorf("ChallengesLeft(%d, %t) = %d, want %d", tt.used, tt.tiebreak, got, tt.want)
			}
		})
	}
}
