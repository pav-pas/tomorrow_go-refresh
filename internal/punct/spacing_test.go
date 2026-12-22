package punct

import "testing"

func TestFixSpacing(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"I was sitting over there ,and then BAMM !!", "I was sitting over there, and then BAMM!!"},
		{"I was thinking ... You were right", "I was thinking... You were right"},
		{"Punctuation tests are ... kinda boring ,what do you think ?", "Punctuation tests are... kinda boring, what do you think?"},
		{"Don not be sad ,because sad backwards is das . And das not good", "Don not be sad, because sad backwards is das. And das not good"},
		{"Ready, set, GO !", "Ready, set, GO!"},
		{"in MY HOUSE ?", "in MY HOUSE?"},
		{"wait !?", "wait!?"},
	}
	for _, c := range cases {
		got := FixSpacing(c.in)
		if got != c.want {
			t.Errorf("FixSpacing(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
