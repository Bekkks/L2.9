package unpack

import (
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

// Unpack распаковывает строку с повторяющимися символами и поддержкой escape
func Unpack(str string) (string, error) {
	if str == "" {
		return "", nil
	}

	var result []rune
	var prev rune
	escaped := false

	for _, r := range str {
		if escaped {
			// Если предыдущий символ был '\', трактуем текущий буквально
			result = append(result, r)
			prev = r
			escaped = false
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}

		if unicode.IsDigit(r) {
			if prev == 0 {
				// строка начинается с цифры или нет предыдущего символа для повторения
				return "", errors.New("некорректная строка: цифра без символа")
			}
			n, _ := strconv.Atoi(string(r))
			for j := 1; j < n; j++ {
				result = append(result, prev)
			}
			continue
		}

		result = append(result, r)
		prev = r
	}

	if escaped {
		// если строка закончилась на '\', это ошибка
		return "", errors.New("некорректная строка: незавершённый escape")
	}

	return string(result), nil
}

func main() {
	testCases := []string{
		"a4bc2d5e",
		"abcd",
		"45",
		"",
		"qwe\\4\\5",
		"qwe\\45",
	}

	for _, tc := range testCases {
		res, err := Unpack(tc)
		if err != nil {
			fmt.Printf("Input: %q -> Error: %v\n", tc, err)
		} else {
			fmt.Printf("Input: %q -> Output: %q\n", tc, res)
		}
	}
}
