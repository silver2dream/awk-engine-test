package rally

import "testing"

func TestGoldenPoint(t *testing.T) {
	tests := []struct {
		name   string
		choice string
		a, b   int
		want   string
	}{
		{name: "deuce side at 3-3", choice: "deuce", a: 3, b: 3, want: "deciding point: receiver on the deuce side"},
		{name: "ad side at 3-3", choice: "ad", a: 3, b: 3, want: "deciding point: receiver on the ad side"},
		{name: "deuce side at 2-3", choice: "deuce", a: 2, b: 3, want: "not a deciding point"},
		{name: "ad side at 3-2", choice: "ad", a: 3, b: 2, want: "not a deciding point"},
		{name: "no choice at 0-0", a: 0, b: 0, want: "not a deciding point"},
		{name: "tie past 3-3", choice: "ad", a: 4, b: 4, want: "not a deciding point"},
		{name: "unsupported side at 3-3", choice: "center", a: 3, b: 3, want: "deciding point"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GoldenPoint(tt.choice, tt.a, tt.b); got != tt.want {
				t.Errorf("GoldenPoint(%q, %d, %d) = %q, want %q", tt.choice, tt.a, tt.b, got, tt.want)
			}
		})
	}
}
