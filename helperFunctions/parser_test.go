package functions

import "testing"

func TestIsBannerFile(t *testing.T) {
	test := []struct {
		name     string
		s        string
		expected bool
	}{
		{
			name:     "standard banner",
			s:        "standard",
			expected: true,
		},
		{
			name:     "shadow banner",
			s:        "shadow",
			expected: true,
		},
		{
			name:     "thinkertoy banner",
			s:        "thinkertoy",
			expected: true,
		},
		{
			name:     "Invalid banner",
			s:        "banana",
			expected: false,
		},
	}

	for _, tt := range test {
		got := IsBannerFile(tt.s)
		if got != tt.expected {
			t.Errorf("got %v want %v", got, tt.expected)
		}

	}

}
