package rally

import "testing"

func TestServiceWinner(t *testing.T) {
	tests := []struct {
		name          string
		serveIn       bool
		returnTouched bool
		returnIn      bool
		want          bool
	}{
		{name: "serve out, untouched, return not in", serveIn: false, returnTouched: false, returnIn: false, want: false},
		{name: "serve out, untouched, return in", serveIn: false, returnTouched: false, returnIn: true, want: false},
		{name: "serve out, touched, return not in", serveIn: false, returnTouched: true, returnIn: false, want: false},
		{name: "serve out, touched, return in", serveIn: false, returnTouched: true, returnIn: true, want: false},
		{name: "ace", serveIn: true, returnTouched: false, returnIn: false, want: false},
		{name: "serve in, untouched, return in", serveIn: true, returnTouched: false, returnIn: true, want: false},
		{name: "service winner", serveIn: true, returnTouched: true, returnIn: false, want: true},
		{name: "serve in, touched, return in", serveIn: true, returnTouched: true, returnIn: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServiceWinner(tt.serveIn, tt.returnTouched, tt.returnIn); got != tt.want {
				t.Errorf("ServiceWinner(%t, %t, %t) = %t, want %t", tt.serveIn, tt.returnTouched, tt.returnIn, got, tt.want)
			}
		})
	}
}
