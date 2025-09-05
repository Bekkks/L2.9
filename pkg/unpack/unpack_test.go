package test

import (
	"testing"
	"unpack-go/cmd/unpack"
)

func TestUnpack(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		wantErr  bool
	}{
		{"a4bc2d5e", "aaaabccddddde", false},
		{"abcd", "abcd", false},
		{"45", "", true},               // только цифры → ошибка
		{"", "", false},                // пустая строка
		{"qwe\\4\\5", "qwe45", false},  // экранирование
		{"qwe\\45", "qwe44444", false}, // экранирование + цифра
		{"\\", "", true},               // незавершённый escape → ошибка
		{"a0", "a", false},             // повтор 0 → ничего не добавляем
	}

	for _, tt := range tests {
		got, err := unpack.Unpack(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("Unpack(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if got != tt.expected {
			t.Errorf("Unpack(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
