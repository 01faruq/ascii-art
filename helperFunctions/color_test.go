package functions

import (
	"reflect"
	"testing"
)

func TestFindMatches(t *testing.T) {

	tests := []struct {
		name    string
		text    string
		subText string
		want    []bool
	}{
		{
			name:    "normal",
			text:    "a king kitten have kit",
			subText: "kit",
			want: []bool{false, false, false, false, false, false, false,
				true, true, true, false, false, false, false, false, false, false, false, false,
				true, true, true},
		},

		{
			name:    "substring longer than text",
			text:    "a king",
			subText: "the kings",
			want:    []bool{false, false, false, false, false, false},
		},
		{
			name:    "empty substring",
			text:    "Hello",
			subText: "",
			want:    []bool{true, true, true, true, true},
		},
		{
			name:    "overlap",
			text:    "aaaa",
			subText: "aa",
			want:    []bool{true, true, true, true},
		},
		{
			name:    "Non-existing substring",
			text:    "hello",
			subText: "xyz",
			want:    []bool{false, false, false, false, false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindMatches(tt.text, tt.subText)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("for text %v, and subText of %v, Expected %v got%v ",
					tt.text, tt.subText, tt.want, got)
			}

		})
	}

}
