package rally

import "testing"

func TestLineCall(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{name: "in", key: "in", want: "In!"},
		{name: "out", key: "out", want: "Out!"},
		{name: "let", key: "let", want: "Let, first serve."},
		{name: "sponsor", key: "sponsor", want: "This call is brought to you by Wilson!"},
		{name: "unknown", key: "unknown", want: ""},
		{name: "empty", key: "", want: ""},
		{name: "header", key: "key", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LineCall(tt.key); got != tt.want {
				t.Errorf("LineCall(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}
