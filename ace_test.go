package rally

import "testing"

func TestAce(t *testing.T) {
	tests := []struct {
		name          string
		serveIn       bool
		returnTouched bool
		want          bool
	}{
		{name: "in and untouched", serveIn: true, returnTouched: false, want: true},
		{name: "in and touched", serveIn: true, returnTouched: true, want: false},
		{name: "out and untouched", serveIn: false, returnTouched: false, want: false},
		{name: "out and touched", serveIn: false, returnTouched: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Ace(tt.serveIn, tt.returnTouched); got != tt.want {
				t.Errorf("Ace(%t, %t) = %t, want %t", tt.serveIn, tt.returnTouched, got, tt.want)
			}
		})
	}
}
