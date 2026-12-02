package rally

import (
	"math"
	"testing"
)

func TestLeader(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want string
	}{
		{name: "server leads", a: 3, b: 1, want: "server"},
		{name: "receiver leads", a: 1, b: 3, want: "receiver"},
		{name: "level", a: 2, b: 2, want: "level"},
		{name: "level at zero", a: 0, b: 0, want: "level"},
		{name: "receiver leads at maximum score", a: math.MaxInt - 1, b: math.MaxInt, want: "receiver"},
		{name: "negative server points", a: -1, b: 2, want: ""},
		{name: "negative receiver points", a: 2, b: -1, want: ""},
		{name: "equal negative points", a: -1, b: -1, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Leader(tt.a, tt.b); got != tt.want {
				t.Errorf("Leader(%d, %d) = %q, want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
