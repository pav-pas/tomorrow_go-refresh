package tags

import (
	"strconv"
	"strings"
	"unicode"

	"go-refresh/internal/cases"
	"go-refresh/internal/numbers"
)

// Apply выполняет теги (hex), (bin), (up), (low), (cap) и формы с числом.
// line — одна строка исходного текста.
// Возвращает строку без тегов, где нужные предыдущие слова уже изменены.
// Пример: Apply("1E (hex) files") → "30 files".
func Apply(line string) string {
	tokens := splitTokens(line)
	out := make([]string, 0, len(tokens))

	for _, tok := range tokens {
		name, count, ok := parseTag(tok)
		if !ok {
			out = append(out, tok)
			continue
		}

		// Тег действует на слова слева и в результат сам не попадает.
		applyToPrevious(out, name, count)
	}

	return strings.Join(out, " ")
}

// splitTokens режет строку на слова и оставляет тег целиком, даже если внутри есть пробел.
// line — исходная строка.
// Возвращает список токенов в исходном порядке.
// Пример: splitTokens("so exciting (up, 2)") → ["so", "exciting", "(up, 2)"].
func splitTokens(line string) []string {
	runes := []rune(line)
	tokens := make([]string, 0)
	i := 0

	for i < len(runes) {
		for i < len(runes) && unicode.IsSpace(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}

		if runes[i] == '(' {
			j := i + 1
			for j < len(runes) && runes[j] != ')' {
				j++
			}
			if j < len(runes) {
				tokens = append(tokens, string(runes[i:j+1]))
				i = j + 1
				continue
			}
		}

		j := i
		for j < len(runes) && !unicode.IsSpace(runes[j]) {
			j++
		}
		tokens = append(tokens, string(runes[i:j]))
		i = j
	}

	return tokens
}

// parseTag разбирает тег преобразования.
// tok — один токен, например "(hex)" или "(up, 2)".
// Возвращает имя правила, число слов и признак, что токен действительно тег.
// Пример: parseTag("(cap, 6)") → "cap", 6, true.
func parseTag(tok string) (string, int, bool) {
	if len(tok) < 3 || tok[0] != '(' || tok[len(tok)-1] != ')' {
		return "", 0, false
	}

	inner := strings.TrimSpace(tok[1 : len(tok)-1])
	parts := strings.Split(inner, ",")
	name := strings.ToLower(strings.TrimSpace(parts[0]))

	switch name {
	case "hex", "bin", "up", "low", "cap":
	default:
		return "", 0, false
	}

	if len(parts) == 1 {
		return name, 1, true
	}
	if len(parts) != 2 || (name != "up" && name != "low" && name != "cap") {
		return "", 0, false
	}

	n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || n < 1 {
		return "", 0, false
	}
	return name, n, true
}

// applyToPrevious меняет count предыдущих слов в уже собранном списке.
// words — слова до тега, name — правило, count — сколько слов затронуть.
// Для hex и bin меняется только одно предыдущее слово.
// Пример: applyToPrevious(["so", "exciting"], "up", 2) сделает ["SO", "EXCITING"].
func applyToPrevious(words []string, name string, count int) {
	if name == "hex" || name == "bin" {
		count = 1
	}

	changed := 0
	for i := len(words) - 1; i >= 0 && changed < count; i-- {
		if !hasWordRune(words[i]) {
			continue
		}
		words[i] = transformWord(words[i], name)
		changed++
	}
}

// transformWord применяет одно правило к слову и сохраняет знаки по краям.
// word — токен, name — hex, bin, up, low или cap.
// Возвращает преобразованный токен.
// Пример: transformWord("times,", "up") → "TIMES,".
func transformWord(word string, name string) string {
	prefix, core, suffix := splitAffix(word)
	if core == "" {
		return word
	}

	switch name {
	case "hex":
		core = numbers.HexToDecimal(core)
	case "bin":
		core = numbers.BinToDecimal(core)
	case "up":
		core = cases.ToUpper(core)
	case "low":
		core = cases.ToLower(core)
	case "cap":
		core = cases.Capitalize(core)
	}

	return prefix + core + suffix
}

// splitAffix отделяет ведущие и хвостовые знаки от середины слова.
// word — токен вроде "1E" или "house?".
// Возвращает префикс, середину и суффикс.
// Пример: splitAffix("GO!") → "", "GO", "!".
func splitAffix(word string) (string, string, string) {
	runes := []rune(word)
	start := 0
	for start < len(runes) && !isWordRune(runes[start]) {
		start++
	}
	end := len(runes)
	for end > start && !isWordRune(runes[end-1]) {
		end--
	}
	return string(runes[:start]), string(runes[start:end]), string(runes[end:])
}

// hasWordRune проверяет, что в токене есть буква или цифра.
// tok — проверяемый токен.
// Возвращает false для отдельной пунктуации вроде ",".
// Пример: hasWordRune("times") → true.
func hasWordRune(tok string) bool {
	for _, r := range tok {
		if isWordRune(r) {
			return true
		}
	}
	return false
}

// isWordRune считает букву или цифру частью слова.
// r — символ.
// Возвращает true для букв и цифр.
// Пример: isWordRune('A') → true.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
