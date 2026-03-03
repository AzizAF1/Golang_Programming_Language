package task

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"testing"
)

// TestConcatStrings проверяет функцию concatStrings.
func TestConcatStrings(t *testing.T) {
	s1 := "Hello"
	s2 := "World"
	expected := "HelloWorld"
	result := concatStrings(s1, s2)
	if result != expected {
		t.Errorf("concatStrings(%q, %q) = %q; ожидалось %q", s1, s2, result, expected)
	}
}

// TestSplitString проверяет функцию splitString.
func TestSplitString(t *testing.T) {
	input := "apple,banana,orange"
	sep := ","
	expected := []string{"apple", "banana", "orange"}
	result := splitString(input, sep)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("splitString(%q, %q) = %v; ожидалось %v", input, sep, result, expected)
	}
}

// TestCountWords проверяет функцию countWords.
func TestCountWords(t *testing.T) {
	input := "Go is a programming language"
	expected := 5
	result := countWords(input)
	if result != expected {
		t.Errorf("countWords(%q) = %d; ожидалось %d", input, result, expected)
	}
}

// TestConcatMethods сравнивает результаты функций concatWithPlusEqual и concatWithBuilder.
func TestConcatMethods(t *testing.T) {
	n := 100
	resultPlus := concatWithPlusEqual(n)
	resultBuilder := concatWithBuilder(n)
	if resultPlus != resultBuilder {
		t.Errorf("Результаты конкатенации различаются: %q vs %q", resultPlus, resultBuilder)
	}
	if len(resultPlus) != n {
		t.Errorf("Длина результата concatWithPlusEqual = %d; ожидалось %d", len(resultPlus), n)
	}
}

// TestPersonString проверяет метод String для типа Person.
func TestPersonString(t *testing.T) {
	p := Person{Name: "Alice", Age: 28}
	expected := "Name: Alice, Age: 28"
	result := p.String()
	if result != expected {
		t.Errorf("Person.String() = %q; ожидалось %q", result, expected)
	}
}

// captureOutput перенаправляет вывод в stdout и возвращает записанную строку.
func captureOutput(f func()) string {
	origStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	r.Close()
	os.Stdout = origStdout
	return buf.String()
}

// TestMyStringBuilder проверяет функциональность MyStringBuilder.
func TestMyStringBuilder(t *testing.T) {
	var sb MyStringBuilder
	input := "Hello, World!"
	_, err := sb.WriteString(input)
	if err != nil {
		t.Fatalf("Ошибка при вызове WriteString: %v", err)
	}
	result := sb.String()
	if result != input {
		t.Errorf("MyStringBuilder.String() = %q; ожидалось %q", result, input)
	}
}

// BenchmarkConcatStrings измеряет производительность функции concatStrings.
func BenchmarkConcatStrings(b *testing.B) {
	s1 := "Hello"
	s2 := "World"
	for i := 0; i < b.N; i++ {
		_ = concatStrings(s1, s2)
	}
}

// BenchmarkSplitString измеряет производительность функции splitString.
func BenchmarkSplitString(b *testing.B) {
	input := "apple,banana,orange,grape,melon"
	sep := ","
	for i := 0; i < b.N; i++ {
		_ = splitString(input, sep)
	}
}

// BenchmarkCountWords измеряет производительность функции countWords.
func BenchmarkCountWords(b *testing.B) {
	input := "Go is a programming language that is expressive, concise, clean, and efficient."
	for i := 0; i < b.N; i++ {
		_ = countWords(input)
	}
}

// BenchmarkConcatWithPlusEqual измеряет производительность функции concatWithPlusEqual.
func BenchmarkConcatWithPlusEqual(b *testing.B) {
	n := 1000
	for i := 0; i < b.N; i++ {
		_ = concatWithPlusEqual(n)
	}
}

// BenchmarkConcatWithBuilder измеряет производительность функции concatWithBuilder.
func BenchmarkConcatWithBuilder(b *testing.B) {
	n := 1000
	for i := 0; i < b.N; i++ {
		_ = concatWithBuilder(n)
	}
}

// BenchmarkPersonString измеряет производительность метода String для типа Person.
func BenchmarkPersonString(b *testing.B) {
	p := Person{Name: "Alice", Age: 28}
	for i := 0; i < b.N; i++ {
		_ = p.String()
	}
}

// BenchmarkMyStringBuilderWrite измеряет производительность метода WriteString для MyStringBuilder.
func BenchmarkMyStringBuilderWrite(b *testing.B) {
	n := 10000
	var sb MyStringBuilder
	for i := 0; i < b.N; i++ {
		// Сброс буфера перед каждой итерацией
		sb.buf = sb.buf[:0]
		for j := 0; j < n; j++ {
			_, _ = sb.WriteString("a")
		}
	}
}

// BenchmarkMyStringBuilderString измеряет производительность метода String для MyStringBuilder.
func BenchmarkMyStringBuilderString(b *testing.B) {
	n := 10000
	var sb MyStringBuilder
	for i := 0; i < n; i++ {
		_, _ = sb.WriteString("a")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sb.String()
	}
}
