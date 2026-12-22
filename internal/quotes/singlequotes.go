package quotes

import "strings"

// Fix убирает пробелы сразу внутри парных одинарных кавычек.
// s — строка, где кавычки уже стоят парами.
// Возвращает строку, где открывающая кавычка прижата к первому слову, закрывающая — к последнему.
// Пример: Fix("' awesome '") → "'awesome'".
func Fix(s string) string {
	runes := []rune(s)
	var b strings.Builder
	opening := true

	for i := 0; i < len(runes); i++ {
		if runes[i] != '\'' {
			b.WriteRune(runes[i])
			continue
		}

		if opening {
			b.WriteRune('\'')
			// Пробелы сразу после открывающей кавычки не нужны.
			for i+1 < len(runes) && runes[i+1] == ' ' {
				i++
			}
			opening = false
			continue
		}

		// Перед закрывающей кавычкой убираем уже записанные пробелы.
		text := b.String()
		text = strings.TrimRight(text, " ")
		b.Reset()
		b.WriteString(text)
		b.WriteRune('\'')
		opening = true
	}

	return b.String()
}
