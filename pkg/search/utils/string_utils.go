package utils

import (
	"regexp"
	"strings"
)

// NormalizeString удаляет лишние пробелы из строки
func NormalizeString(s string) string {
	return strings.TrimSpace(s)
}

// IsSimilarLine проверяет схожесть двух строк
func IsSimilarLine(s1, s2 string) bool {
	s1 = NormalizeString(s1)
	s2 = NormalizeString(s2)

	// Если строки идентичны после нормализации
	if s1 == s2 {
		return true
	}

	// Разбиваем строки на слова
	words1 := strings.Fields(s1)
	words2 := strings.Fields(s2)

	// Если количество слов разное, строки не похожи
	if len(words1) != len(words2) {
		return false
	}

	// Считаем количество совпадающих слов
	matches := 0
	for i := 0; i < len(words1); i++ {
		if words1[i] == words2[i] {
			matches++
		}
	}

	// Вычисляем процент совпадения
	similarity := float64(matches) / float64(len(words1)) * 100
	return similarity >= 50 // Считаем строки похожими, если совпадает 50% или более слов
}

// IsSimilarLineWithVariables проверяет схожесть двух строк с учетом переменных
func IsSimilarLineWithVariables(s1, s2 string) bool {
	s1 = NormalizeString(s1)
	s2 = NormalizeString(s2)

	// Если строки идентичны после нормализации
	if s1 == s2 {
		return true
	}

	// Разбиваем строки на слова
	words1 := strings.Fields(s1)
	words2 := strings.Fields(s2)

	// Если количество слов разное, строки не похожи
	if len(words1) != len(words2) {
		return false
	}

	// Считаем количество совпадающих слов и слов, которые могут быть переменными
	matches := 0
	potentialVariables := 0
	for i := 0; i < len(words1); i++ {
		if words1[i] == words2[i] {
			matches++
		} else {
			// Проверяем, может ли это быть переменной
			// Переменная обычно содержит буквы, цифры и подчеркивания
			if isPotentialVariable(words1[i]) && isPotentialVariable(words2[i]) {
				potentialVariables++
			}
		}
	}

	// Вычисляем процент совпадения, учитывая потенциальные переменные
	totalWords := len(words1)
	effectiveMatches := matches + potentialVariables
	similarity := float64(effectiveMatches) / float64(totalWords) * 100

	return similarity >= 80 // Считаем строки похожими, если совпадает 80% или более слов с учетом переменных
}

// isPotentialVariable проверяет, может ли слово быть переменной
func isPotentialVariable(word string) bool {
	// Переменная должна содержать только буквы, цифры и подчеркивания
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, word)
	return matched
}

// Max возвращает максимальное из двух чисел
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Min возвращает минимальное из двух чисел
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ExtractVariablesFromError извлекает переменные из сообщения об ошибке
// Например, из "Value 'listKind' might be 'subsetKind'" извлечет ["listKind", "subsetKind"]
func ExtractVariablesFromError(errorMsg string) []string {
	// Ищем все переменные в одинарных кавычках
	re := regexp.MustCompile(`'([^']+)'`)
	matches := re.FindAllStringSubmatch(errorMsg, -1)

	var variables []string
	for _, match := range matches {
		if len(match) > 1 {
			variables = append(variables, match[1])
		}
	}

	return variables
}
