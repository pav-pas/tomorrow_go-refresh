package ai

import "testing"

func TestExtractKeywordsDickens(t *testing.T) {
	text := "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."
	got := ExtractKeywords(text)
	want := "Keywords: was, age, epoch, season, times"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExtractKeywordsShortAndEmpty(t *testing.T) {
	if got := ExtractKeywords("was was age"); got != "Keywords: was, age" {
		t.Errorf("short list: %q", got)
	}
	if got := ExtractKeywords("the and of"); got != "Keywords: (none)" {
		t.Errorf("only stopwords: %q", got)
	}
	if got := ExtractKeywords(""); got != "Keywords: (none)" {
		t.Errorf("empty: %q", got)
	}
}

func TestExtractKeywordsTieBreak(t *testing.T) {
	got := ExtractKeywords("pear apple pear apple")
	if got != "Keywords: apple, pear" {
		t.Errorf("tie break: %q", got)
	}
}
