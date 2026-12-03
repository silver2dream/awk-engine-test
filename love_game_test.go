package rally

import "testing"

func TestLoveGame(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want bool
	}{
		{"first wins to love", 4, 0, true},
		{"second wins to love", 0, 4, true},
		{"4-1", 4, 1, false},
		{"1-4", 1, 4, false},
		{"0-0", 0, 0, false},
		{"5-0", 5, 0, false},
		{"0-5", 0, 5, false},
		{"3-0 unfinished", 3, 0, false},
		{"negative a", -1, 4, false},
		{"negative b", 4, -1, false},
		{"both negative", -4, -4, false},
		{"negative with zero", -4, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LoveGame(tt.a, tt.b); got != tt.want {
				t.Errorf("LoveGame(%d, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
