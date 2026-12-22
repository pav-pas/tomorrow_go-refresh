package ai

import (
	"sort"
	"strings"
)

var stopwords = map[string]bool{
	"the": true, "and": true, "of": true, "to": true, "is": true,
	"in": true, "it": true, "that": true, "a": true, "an": true,
	"for": true, "on": true, "with": true, "as": true, "by": true,
	"at": true, "from": true, "this": true, "these": true, "those": true,
	"de": true, "la": true, "le": true, "les": true, "et": true,
	"un": true, "une": true, "des": true,
}

// ExtractKeywords выбирает до пяти самых частых слов текста.
// text — уже обработанный текст.
// Возвращает строку "Keywords: ..." или "Keywords: (none)", если значимых слов нет.
// Пример: ExtractKeywords("was was age") → "Keywords: was, age".
func ExtractKeywords(text string) string {
	freq := map[string]int{}
	for _, word := range keywordTokens(text) {
		if stopwords[word] {
			continue
		}
		freq[word]++
	}

	if len(freq) == 0 {
		return "Keywords: (none)"
	}

	type pair struct {
		word  string
		count int
	}
	list := make([]pair, 0, len(freq))
	for word, count := range freq {
		list = append(list, pair{word, count})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].word < list[j].word
	})

	limit := 5
	if len(list) < limit {
		limit = len(list)
	}

	words := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		words = append(words, list[i].word)
	}
	return "Keywords: " + strings.Join(words, ", ")
}

// keywordTokens режет текст на слова из букв, цифр и апострофа.
// text — исходный текст.
// Возвращает слова в нижнем регистре.
// Пример: keywordTokens("Best of TIMES!") → ["best", "of", "times"].
func keywordTokens(text string) []string {
	lower := strings.ToLower(text)
	var words []string
	var cur []rune

	flush := func() {
		if len(cur) == 0 {
			return
		}
		words = append(words, string(cur))
		cur = cur[:0]
	}

	for _, r := range lower {
		if isKeywordRune(r) {
			cur = append(cur, r)
			continue
		}
		flush()
	}
	flush()
	return words
}

// isKeywordRune проверяет символ слова для --keywords.
// r — символ уже в нижнем регистре.
// Возвращает true для a-z, 0-9 и апострофа.
// Пример: isKeywordRune('a') → true.
func isKeywordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '\''
}
