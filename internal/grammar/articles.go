package grammar

import (
	"strings"
	"unicode"
)

// FixArticles меняет отдельное слово a/A на an/An перед словом на гласную или h.
// s — уже обработанный текст.
// Возвращает текст с исправленными артиклями; регистр исходного a сохраняется.
// Пример: FixArticles("A amazing rock") → "An amazing rock".
func FixArticles(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words)-1; i++ {
		if words[i] != "a" && words[i] != "A" {
			continue
		}
		if startsWithVowelOrH(words[i+1]) {
			if words[i] == "a" {
				words[i] = "an"
			} else {
				words[i] = "An"
			}
		}
	}
	return strings.Join(words, " ")
}

// startsWithVowelOrH смотрит первую букву следующего слова.
// word — следующее слово, возможно с кавычкой или знаком в начале.
// Возвращает true, если первая буква — a, e, i, o, u или h без учёта регистра.
// Пример: startsWithVowelOrH("untold") → true.
func startsWithVowelOrH(word string) bool {
	for _, r := range word {
		if !unicode.IsLetter(r) {
			continue
		}
		switch unicode.ToLower(r) {
		case 'a', 'e', 'i', 'o', 'u', 'h':
			return true
		default:
			return false
		}
	}
	return false
}
