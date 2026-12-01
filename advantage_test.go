package rally

import "testing"

func TestAdvantage(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want string
	}{
		{name: "first deuce", a: 3, b: 3, want: "deuce"},
		{name: "first leads", a: 4, b: 3, want: "advantage first"},
		{name: "second leads", a: 3, b: 4, want: "advantage second"},
		{name: "later deuce", a: 5, b: 5, want: "deuce"},
		{name: "second leads after another deuce", a: 5, b: 6, want: "advantage second"},
		{name: "before deuce", a: 3, b: 2, want: ""},
		{name: "game won", a: 5, b: 3, want: ""},
		{name: "negative points", a: -1, b: 3, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Advantage(tt.a, tt.b); got != tt.want {
				t.Errorf("Advantage(%d, %d) = %q, want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
