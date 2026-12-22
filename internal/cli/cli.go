package cli

import (
	"fmt"
	"os"

	"go-refresh/internal/ai"
	"go-refresh/internal/pipeline"
)

// Run читает аргументы, обрабатывает файл и при необходимости печатает --lang и --keywords.
// args — аргументы без имени программы.
// Возвращает код выхода: 0 при успехе, 1 если аргументы или файлы неверные.
// Пример: Run([]string{"sample.txt", "result.txt", "--lang"}).
func Run(args []string) int {
	lang := false
	keywords := false
	files := make([]string, 0, 2)

	for _, arg := range args {
		switch arg {
		case "--lang":
			lang = true
		case "--keywords":
			keywords = true
		default:
			files = append(files, arg)
		}
	}

	if len(files) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <input file> <output file> [--lang] [--keywords]")
		return 1
	}

	input, err := os.ReadFile(files[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read %s: %v\n", files[0], err)
		return 1
	}

	result := pipeline.Process(string(input))
	if err := os.WriteFile(files[1], []byte(result), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "cannot write %s: %v\n", files[1], err)
		return 1
	}

	// Флаги печатают строку в stdout, текст всё равно пишется в выходной файл.
	if lang {
		fmt.Println(ai.DetectLanguage(result))
	}
	if keywords {
		fmt.Println(ai.ExtractKeywords(result))
	}
	return 0
}
