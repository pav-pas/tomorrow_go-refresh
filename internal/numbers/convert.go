package numbers

import "strconv"

// HexToDecimal переводит шестнадцатеричную запись в десятичную строку.
// word — число в hex, например "1E" или "1a".
// Возвращает десятичную запись; если разбор не удался, исходное слово.
// Пример: HexToDecimal("1E") → "30".
func HexToDecimal(word string) string {
	n, err := strconv.ParseInt(word, 16, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(n, 10)
}

// BinToDecimal переводит двоичную запись в десятичную строку.
// word — число из 0 и 1, например "10" или "101".
// Возвращает десятичную запись; если разбор не удался, исходное слово.
// Пример: BinToDecimal("10") → "2".
func BinToDecimal(word string) string {
	n, err := strconv.ParseInt(word, 2, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(n, 10)
}
