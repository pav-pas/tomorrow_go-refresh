package ai

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

var englishWords = map[string]bool{
	"the": true, "and": true, "of": true, "to": true, "is": true,
	"in": true, "you": true, "it": true, "that": true,
}

var frenchWords = map[string]bool{
	"le": true, "la": true, "les": true, "de": true, "et": true,
	"un": true, "une": true, "est": true, "dans": true, "vous": true,
}

// DetectLanguage определяет, похож ли текст на английский или французский.
// text — уже обработанный текст.
// Возвращает одну строку вида "Language: English (100%)" или "Language: Unknown".
// Пример: DetectLanguage("the cat is in the house") → "Language: English (100%)".
func DetectLanguage(text string) string {
	eng, fr := countSignals(text)
	total := eng + fr
	if total == 0 {
		return "Language: Unknown"
	}

	if eng >= fr {
		pct := int(math.Round(float64(eng) * 100 / float64(total)))
		return fmt.Sprintf("Language: English (%d%%)", pct)
	}

	pct := int(math.Round(float64(fr) * 100 / float64(total)))
	return fmt.Sprintf("Language: French (%d%%)", pct)
}

// countSignals считает словарные сигналы и французские буквы с акцентом.
// text — проверяемый текст.
// Возвращает число английских и французских сигналов.
// Пример: для "the café" будет 1 английский сигнал и 1 французский акцент.
func countSignals(text string) (int, int) {
	eng := 0
	fr := 0

	for _, word := range splitWords(text) {
		if englishWords[word] {
			eng++
		}
		if frenchWords[word] {
			fr++
		}
	}

	for _, r := range text {
		if isFrenchAccent(r) {
			fr++
		}
	}

	return eng, fr
}

// splitWords выделяет целые слова из букв и апострофа.
// text — исходный текст.
// Возвращает слова в нижнем регистре; "theatre" остаётся одним словом.
// Пример: splitWords("The cat.") → ["the", "cat"].
func splitWords(text string) []string {
	var words []string
	var cur []rune

	flush := func() {
		if len(cur) == 0 {
			return
		}
		words = append(words, strings.ToLower(string(cur)))
		cur = cur[:0]
	}

	for _, r := range text {
		if unicode.IsLetter(r) || r == '\'' {
			cur = append(cur, r)
			continue
		}
		flush()
	}
	flush()
	return words
}

// isFrenchAccent проверяет буквы, которые задание считает французским сигналом.
// r — символ текста.
// Возвращает true для é è à ç ô î û и тех же букв в верхнем регистре.
// Пример: isFrenchAccent('é') → true.
func isFrenchAccent(r rune) bool {
	switch r {
	case 'é', 'è', 'à', 'ç', 'ô', 'î', 'û',
		'É', 'È', 'À', 'Ç', 'Ô', 'Î', 'Û':
		return true
	}
	return false
}
