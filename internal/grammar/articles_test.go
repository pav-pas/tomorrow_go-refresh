package grammar

import "testing"

func TestFixArticles(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"There is no greater agony than bearing a untold story inside you.", "There is no greater agony than bearing an untold story inside you."},
		{"There it was. A amazing rock!", "There it was. An amazing rock!"},
		{"I am a optimist, but a optimist who carries a raincoat.", "I am an optimist, but an optimist who carries a raincoat."},
		{"a house and a apple", "an house and an apple"},
		{"a cat and a dog", "a cat and a dog"},
		{"A hour later", "An hour later"},
		{"banana and cat", "banana and cat"},
	}
	for _, c := range cases {
		got := FixArticles(c.in)
		if got != c.want {
			t.Errorf("FixArticles(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
