package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert автоматически определяет, является ли входная строка кодом Морзе или обычным текстом,
// и выполняет соответствующую конвертацию.
// Если передан код Морзе, возвращает обычный текст.
// Если передан обычный текст, возвращает код Морзе.
func Convert(data string) (string, error) {
	// Удаляем пробелы по краям для проверки
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", nil
	}

	// Проверяем, является ли строка кодом Морзе
	// Код Морзе содержит только точки, тире и пробелы
	if isMorseCode(trimmed) {
		// Конвертируем код Морзе в текст
		return morse.ToText(trimmed), nil
	}

	// Иначе это обычный текст, конвертируем в код Морзе
	return morse.ToMorse(trimmed), nil
}

// isMorseCode проверяет, является ли строка кодом Морзе.
// Код Морзе содержит только точки (.), тире (-) и пробелы.
func isMorseCode(s string) bool {
	// Если строка пустая, это не код Морзе
	if len(s) == 0 {
		return false
	}

	// Проверяем каждый символ
	for _, r := range s {
		// Допустимые символы: точка, тире, пробел
		if r != '.' && r != '-' && r != ' ' {
			return false
		}
	}

	// Дополнительная проверка: код Морзе должен содержать хотя бы одну точку или тире
	hasDotOrDash := strings.Contains(s, ".") || strings.Contains(s, "-")
	if !hasDotOrDash {
		return false
	}

	return true
}
