package rally

import "testing"

func TestDoubleFault(t *testing.T) {
	tests := []struct {
		name   string
		faults int
		want   bool
	}{
		{name: "no faults", faults: 0, want: false},
		{name: "one fault", faults: 1, want: false},
		{name: "two faults", faults: 2, want: true},
		{name: "above the threshold", faults: 3, want: true},
		{name: "negative count", faults: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DoubleFault(tt.faults); got != tt.want {
				t.Errorf("DoubleFault(%d) = %t, want %t", tt.faults, got, tt.want)
			}
		})
	}
}
