package rally

import "testing"

func TestUmpireLine(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{name: "ace", key: "ace", want: "Ace! Clean as a whistle."},
		{name: "fault", key: "fault", want: "Fault."},
		{name: "out", key: "out", want: "Out! He crushed that one into the back fence."},
		{name: "legend", key: "legend", want: "A serve worthy of Roger Federer!"},
		{name: "match", key: "match", want: "Game, set and match."},
		{name: "unknown key", key: "unknown", want: ""},
		{name: "empty key", key: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UmpireLine(tt.key); got != tt.want {
				t.Errorf("UmpireLine(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}
