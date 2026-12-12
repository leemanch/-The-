package main

import (
	"strings"
	"testing"
)

func TestCommentLimits(t *testing.T) {
	for _, test := range []struct {
		raw, want string
	}{
		{"  Илья   ло\r\n \t\n\n\n х  ", "Илья ло\nх"},
		{"\n\t \r\n", ""},
		{"а\u2028\nб\u2029в", "а\nб\nв"},
		{strings.Repeat("🍔", 100), strings.Repeat("🍔", 100)},
	} {
		i := input{Comment: test.raw}
		if err := i.validateComment(); err != nil || i.Comment != test.want {
			t.Errorf("comment %q: got %q, err %v", test.raw, i.Comment, err)
		}
	}
	for _, text := range []string{"а\nб\nв\nг", strings.Repeat("я", 101)} {
		i := input{Taste: 10, Looks: 10, Comment: text}
		if i.validateReview() == nil {
			t.Errorf("accepted oversized comment %q", text)
		}
	}
}
