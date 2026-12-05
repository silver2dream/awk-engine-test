package rally

import "testing"

func TestRallyLength(t *testing.T) {
	tests := []struct {
		name  string
		shots int
		want  string
	}{
		{name: "negative shots", shots: -1, want: ""},
		{name: "zero shots", shots: 0, want: "short rally"},
		{name: "highest short count", shots: 4, want: "short rally"},
		{name: "lowest medium count", shots: 5, want: "medium rally"},
		{name: "highest medium count", shots: 8, want: "medium rally"},
		{name: "lowest long count", shots: 9, want: "long rally"},
		{name: "above long threshold", shots: 10, want: "long rally"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RallyLength(tt.shots); got != tt.want {
				t.Errorf("RallyLength(%d) = %q, want %q", tt.shots, got, tt.want)
			}
		})
	}
}
