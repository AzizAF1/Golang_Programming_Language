package task2

import (
	"bytes"
	"io"
	"os"
	"testing"
)

// captureOutput перенаправляет вывод и возвращает строку, записанную в stdout.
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

func TestProcessValueString(t *testing.T) {
	output := captureOutput(func() {
		ProcessValue("golang")
	})
	expected := "GOLANG\n"
	if output != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, output)
	}
}

func TestProcessValueInt(t *testing.T) {
	output := captureOutput(func() {
		ProcessValue(21)
	})
	expected := "42\n"
	if output != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, output)
	}
}

func TestProcessValueFloat(t *testing.T) {
	output := captureOutput(func() {
		ProcessValue(3.14)
	})
	expected := "6.28\n"
	if output != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, output)
	}
}

func TestProcessValueUnknown(t *testing.T) {
	output := captureOutput(func() {
		ProcessValue(true)
	})
	expected := "Неизвестный тип\n"
	if output != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, output)
	}
}

// BenchmarkProcessValueString измеряет производительность обработки строкового значения.
func BenchmarkProcessValueString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessValue("golang")
	}
}
