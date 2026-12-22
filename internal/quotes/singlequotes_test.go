package quotes

import "testing"

func TestFix(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"I am exactly how they describe me: ' awesome '", "I am exactly how they describe me: 'awesome'"},
		{"As Elton John said: ' I am the most well-known homosexual in the world '", "As Elton John said: 'I am the most well-known homosexual in the world'"},
		{"Harold Wilson: ' I am a optimist, but a optimist who carries a raincoat. '", "Harold Wilson: 'I am a optimist, but a optimist who carries a raincoat.'"},
		{"' hello '", "'hello'"},
		{"no quotes here", "no quotes here"},
	}
	for _, c := range cases {
		got := Fix(c.in)
		if got != c.want {
			t.Errorf("Fix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
