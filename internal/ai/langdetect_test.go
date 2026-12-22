package ai

import "testing"

func TestDetectLanguage(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Punctuation tests are... kinda boring, what do you think?", "Language: English (100%)"},
		{"the menu is in the café and the prices are à la carte", "Language: English (67%)"},
		{"le chat est dans la maison", "Language: French (100%)"},
		{"hello there", "Language: Unknown"},
		{"theatre quiet", "Language: Unknown"},
		{"", "Language: Unknown"},
	}
	for _, c := range cases {
		got := DetectLanguage(c.in)
		if got != c.want {
			t.Errorf("DetectLanguage(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTheatreDoesNotCountThe(t *testing.T) {
	eng, fr := countSignals("theatre")
	if eng != 0 || fr != 0 {
		t.Errorf("theatre counted as signal: eng=%d fr=%d", eng, fr)
	}
}
