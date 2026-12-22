package cases

import "unicode"

// ToUpper поднимает все буквы слова в верхний регистр.
// s — исходная строка.
// Возвращает строку, где буквы стали заглавными, остальные символы без изменений.
// Пример: ToUpper("go") → "GO".
func ToUpper(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		runes[i] = unicode.ToUpper(r)
	}
	return string(runes)
}

// ToLower опускает все буквы слова в нижний регистр.
// s — исходная строка.
// Возвращает строку, где буквы стали строчными, остальные символы без изменений.
// Пример: ToLower("SHOUTING") → "shouting".
func ToLower(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}

// Capitalize делает первую букву заглавной, остальные строчными.
// s — слово, возможно с пунктуацией по краям.
// Возвращает слово в виде Foolish для входа fOOLISH; пустая строка остаётся пустой.
// Пример: Capitalize("bridge") → "Bridge".
func Capitalize(s string) string {
	runes := []rune(s)
	seenLetter := false
	for i, r := range runes {
		if !unicode.IsLetter(r) {
			continue
		}
		if !seenLetter {
			runes[i] = unicode.ToUpper(r)
			seenLetter = true
			continue
		}
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}
