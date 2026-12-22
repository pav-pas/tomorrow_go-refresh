package cases

import "testing"

func TestToUpper(t *testing.T) {
	if got := ToUpper("go"); got != "GO" {
		t.Errorf("ToUpper(go) = %q", got)
	}
	if got := ToUpper("TIMES,"); got != "TIMES," {
		t.Errorf("ToUpper kept punctuation wrong: %q", got)
	}
}

func TestToLower(t *testing.T) {
	if got := ToLower("SHOUTING"); got != "shouting" {
		t.Errorf("ToLower(SHOUTING) = %q", got)
	}
}

func TestCapitalize(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"bridge", "Bridge"},
		{"fOOLISH", "Foolish"},
		{"it", "It"},
		{"how", "How"},
		{"", ""},
		{"harold", "Harold"},
	}
	for _, c := range cases {
		got := Capitalize(c.in)
		if got != c.want {
			t.Errorf("Capitalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
