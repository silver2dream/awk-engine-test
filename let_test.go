package rally

import "testing"

func TestIsLet(t *testing.T) {
	tests := []struct {
		name       string
		touchedNet bool
		landedIn   bool
		want       bool
	}{
		{name: "touched net and landed in", touchedNet: true, landedIn: true, want: true},
		{name: "touched net and landed out", touchedNet: true, landedIn: false, want: false},
		{name: "cleared net and landed in", touchedNet: false, landedIn: true, want: false},
		{name: "cleared net and landed out", touchedNet: false, landedIn: false, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLet(tt.touchedNet, tt.landedIn); got != tt.want {
				t.Errorf("IsLet(%t, %t) = %t, want %t", tt.touchedNet, tt.landedIn, got, tt.want)
			}
		})
	}
}
