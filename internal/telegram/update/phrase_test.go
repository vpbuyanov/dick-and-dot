package update

import "testing"

func TestDignityLabel(t *testing.T) {
	tests := []struct {
		name   string
		length int64
		want   string
	}{
		{name: "non-positive", length: 0, want: "фантом"},
		{name: "tiny", length: 3, want: "малыш"},
		{name: "regular", length: 12, want: "писюн"},
		{name: "mid", length: 25, want: "пипидастр"},
		{name: "large", length: 45, want: "дрын"},
		{name: "huge", length: 120, want: "исполин"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dignityLabel(tt.length); got != tt.want {
				t.Fatalf("dignityLabel(%d) = %q, want %q", tt.length, got, tt.want)
			}
		})
	}
}
