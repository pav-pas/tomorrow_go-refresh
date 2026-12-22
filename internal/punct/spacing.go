package punct

import "strings"

const marks = ".,!?:;"

// FixSpacing прижимает знаки . , ! ? : ; к предыдущему слову
// и ставит один пробел перед следующим словом.
// s — строка после снятия тегов.
// Возвращает строку с исправленными пробелами; группы вроде ... и !? не разрываются.
// Пример: FixSpacing("BAMM !!") → "BAMM!!".
func FixSpacing(s string) string {
	runes := []rune(s)
	var b strings.Builder
	i := 0

	for i < len(runes) {
		r := runes[i]

		// Пробел перед знаком убираем: знак должен стоять сразу после слова.
		if r == ' ' {
			j := i
			for j < len(runes) && runes[j] == ' ' {
				j++
			}
			if j < len(runes) && isMark(runes[j]) {
				i = j
				continue
			}
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			i = j
			continue
		}

		if isMark(r) {
			// Группа знаков пишется целиком, без пробелов внутри.
			for i < len(runes) && isMark(runes[i]) {
				b.WriteRune(runes[i])
				i++
			}
			// После группы нужен пробел, если дальше ещё есть текст.
			k := i
			for k < len(runes) && runes[k] == ' ' {
				k++
			}
			if k < len(runes) && !isMark(runes[k]) {
				b.WriteByte(' ')
			}
			i = k
			continue
		}

		b.WriteRune(r)
		i++
	}

	return strings.TrimSpace(b.String())
}

// isMark проверяет, что символ входит в набор знаков из задания.
// r — проверяемый символ.
// Возвращает true для . , ! ? : ;
// Пример: isMark(',') → true.
func isMark(r rune) bool {
	return strings.ContainsRune(marks, r)
}
