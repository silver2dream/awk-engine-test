package rally

import "testing"

func TestServeOutcome(t *testing.T) {
	tests := []struct {
		name     string
		firstIn  bool
		secondIn bool
		want     string
	}{
		{name: "both in", firstIn: true, secondIn: true, want: "first serve"},
		{name: "first in and second out", firstIn: true, secondIn: false, want: "first serve"},
		{name: "first out and second in", firstIn: false, secondIn: true, want: "second serve"},
		{name: "both out", firstIn: false, secondIn: false, want: "double fault"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServeOutcome(tt.firstIn, tt.secondIn); got != tt.want {
				t.Errorf("ServeOutcome(%t, %t) = %q, want %q", tt.firstIn, tt.secondIn, got, tt.want)
			}
		})
	}
}
