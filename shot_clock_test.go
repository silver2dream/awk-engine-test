package rally

import "testing"

func TestShotClock(t *testing.T) {
	tests := []struct {
		name    string
		seconds int
		want    string
	}{
		{name: "zero seconds", seconds: 0, want: "in time"},
		{name: "before the limit", seconds: 10, want: "in time"},
		{name: "at the limit", seconds: 25, want: "in time"},
		{name: "one second over the limit", seconds: 26, want: "time violation"},
		{name: "well over the limit", seconds: 40, want: "time violation"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShotClock(tt.seconds); got != tt.want {
				t.Errorf("ShotClock(%d) = %q, want %q", tt.seconds, got, tt.want)
			}
		})
	}
}
