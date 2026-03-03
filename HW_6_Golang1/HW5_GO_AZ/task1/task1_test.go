package task1

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"
)

// TestCircleArea проверяет корректность вычисления площади для Circle.
func TestCircleArea(t *testing.T) {
	circle := Circle{Radius: 5}
	expected := 3.14159 * 25 // 3.14159 * 5^2
	if area := circle.Area(); area != expected {
		t.Errorf("Ожидалось %f, получено %f", expected, area)
	}
}

// TestRectangleArea проверяет корректность вычисления площади для Rectangle.
func TestRectangleArea(t *testing.T) {
	rectangle := Rectangle{Width: 4, Height: 3}
	expected := 12.0
	if area := rectangle.Area(); area != expected {
		t.Errorf("Ожидалось %f, получено %f", expected, area)
	}
}

// TestPrintAreaOutput проверяет вывод функции PrintArea.
func TestPrintAreaOutput(t *testing.T) {
	// Сохраняем исходный stdout.
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	circle := Circle{Radius: 5}
	PrintArea(circle)
	w.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	os.Stdout = origStdout

	expectedOutput := fmt.Sprintf("Площадь: %f\n", circle.Area())
	if buf.String() != expectedOutput {
		t.Errorf("Ожидалось %q, получено %q", expectedOutput, buf.String())
	}
}

// BenchmarkCircleArea измеряет производительность метода Area для Circle.
func BenchmarkCircleArea(b *testing.B) {
	circle := Circle{Radius: 5}
	for i := 0; i < b.N; i++ {
		_ = circle.Area()
	}
}

// BenchmarkRectangleArea измеряет производительность метода Area для Rectangle.
func BenchmarkRectangleArea(b *testing.B) {
	rect := Rectangle{Width: 4, Height: 3}
	for i := 0; i < b.N; i++ {
		_ = rect.Area()
	}
}
