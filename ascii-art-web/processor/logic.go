package processor

import (
	"bufio"
	"os"
	"strings"
)

func Generate(text, banner string) (string, error) {
	// Заменяем строковый литерал "\n" на реальный символ переноса строки
	text = strings.ReplaceAll(text, "\\n", "\n")
	text = strings.ReplaceAll(text, "\r\n", "\n")

	filePath := "fonts/" + banner + ".txt"
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	inputLines := strings.Split(text, "\n")
	
	// Проверка: если весь ввод состоит только из новой строки
	allEmpty := true
	for _, l := range inputLines {
		if l != "" {
			allEmpty = false
			break
		}
	}
	if allEmpty && len(inputLines) > 0 {
		return strings.Repeat("\n", len(inputLines)-1), nil
	}

	var result strings.Builder
	for _, line := range inputLines {
		if line == "" {
			result.WriteString("\n")
			continue
		}
		// Рисуем 8 строк ASCII-арта
		for i := 1; i <= 8; i++ {
			for _, char := range line {
				// Формула: (код символа - 32) * 9 строк в блоке + номер текущей строки
				startLine := int(char-32)*9 + i
				if startLine < len(lines) {
					result.WriteString(lines[startLine])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}