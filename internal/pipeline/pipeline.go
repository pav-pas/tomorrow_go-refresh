package pipeline

import (
	"strings"

	"go-refresh/internal/grammar"
	"go-refresh/internal/punct"
	"go-refresh/internal/quotes"
	"go-refresh/internal/tags"
)

// Process прогоняет текст через правила в порядке из задания.
// text — содержимое входного файла.
// Возвращает готовый текст: сначала теги, потом пунктуация и кавычки, затем артикли.
// Пример: Process("it (cap) was") → "It was".
func Process(text string) string {
	endsWithNewline := strings.HasSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\n")
	text = strings.ReplaceAll(text, "\r\n", "\n")

	if text == "" {
		if endsWithNewline {
			return "\n"
		}
		return ""
	}

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = processLine(strings.TrimRight(line, "\r"))
	}

	out := strings.Join(lines, "\n")
	if endsWithNewline {
		out += "\n"
	}
	return out
}

// processLine применяет все правила к одной строке.
// line — строка без символа перевода строки.
// Возвращает обработанную строку; пустая строка не меняется.
// Пример: processLine("a amazing") → "an amazing".
func processLine(line string) string {
	if strings.TrimSpace(line) == "" {
		return ""
	}

	// 1. Теги меняют слова и удаляются.
	line = tags.Apply(line)

	// 2. Пробелы у пунктуации и кавычек.
	line = punct.FixSpacing(line)
	line = quotes.Fix(line)

	// 3. Артикль a/an смотрит уже на следующее слово.
	line = grammar.FixArticles(line)
	return line
}
