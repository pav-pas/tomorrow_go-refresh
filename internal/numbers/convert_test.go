package numbers

import "testing"

func TestHexToDecimal(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1E", "30"},
		{"1a", "26"},
		{"42", "66"},
		{"ff", "255"},
		{"0", "0"},
	}
	for _, c := range cases {
		got := HexToDecimal(c.in)
		if got != c.want {
			t.Errorf("HexToDecimal(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBinToDecimal(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"10", "2"},
		{"101", "5"},
		{"0", "0"},
		{"1111", "15"},
	}
	for _, c := range cases {
		got := BinToDecimal(c.in)
		if got != c.want {
			t.Errorf("BinToDecimal(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
