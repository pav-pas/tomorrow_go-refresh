package tags

import "testing"

func TestApply(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1E (hex) files were added", "30 files were added"},
		{"It has been 10 (bin) years", "It has been 2 years"},
		{"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", "Simply add 66 and 2 and you will see the result is 68."},
		{"Ready, set, go (up) !", "Ready, set, GO !"},
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		{"Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		{"fOOLISH (cap)", "Foolish"},
		{"This is so exciting (up, 2)", "This is SO EXCITING"},
		{"it (cap) was the worst of times (up) ,", "It was the worst of TIMES ,"},
		{"I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure", "I have to pack 5 outfits. Packed 26 just to be sure"},
		{"harold wilson (cap, 2)", "Harold Wilson"},
	}
	for _, c := range cases {
		got := Apply(c.in)
		if got != c.want {
			t.Errorf("Apply(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
