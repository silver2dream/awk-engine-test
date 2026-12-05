package rally

import "testing"

func TestServeSpeedClass(t *testing.T) {
	tests := []struct {
		name string
		kmh  int
		want string
	}{
		{name: "negative speed", kmh: -25, want: "invalid"},
		{name: "just below zero", kmh: -1, want: "invalid"},
		{name: "zero", kmh: 0, want: "slow"},
		{name: "slow serve", kmh: 100, want: "slow"},
		{name: "highest slow speed", kmh: 139, want: "slow"},
		{name: "lowest medium speed", kmh: 140, want: "medium"},
		{name: "medium serve", kmh: 160, want: "medium"},
		{name: "highest medium speed", kmh: 179, want: "medium"},
		{name: "lowest fast speed", kmh: 180, want: "fast"},
		{name: "fast serve", kmh: 200, want: "fast"},
		{name: "highest fast speed", kmh: 219, want: "fast"},
		{name: "lowest cannon speed", kmh: 220, want: "cannon"},
		{name: "cannon serve", kmh: 240, want: "cannon"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServeSpeedClass(tt.kmh); got != tt.want {
				t.Errorf("ServeSpeedClass(%d) = %q, want %q", tt.kmh, got, tt.want)
			}
		})
	}
}
