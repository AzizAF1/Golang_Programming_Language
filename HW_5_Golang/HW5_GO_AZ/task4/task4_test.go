package task4

import (
	"testing"
)

// TestCallMethod_Greet проверяет динамический вызов метода Greet.
func TestCallMethod_Greet(t *testing.T) {
	testObj := Test{}
	result, err := CallMethod(testObj, "Greet", "World")
	if err != nil {
		t.Fatalf("CallMethod вернул ошибку: %v", err)
	}
	if len(result) == 0 {
		t.Fatalf("CallMethod не вернул результатов")
	}
	expected := "Hello, World"
	if result[0].Interface() != expected {
		t.Errorf("CallMethod Greet = %v; want %v", result[0].Interface(), expected)
	}
}

// TestCallMethod_Multiply проверяет динамический вызов метода Multiply.
func TestCallMethod_Multiply(t *testing.T) {
	testObj := Test{}
	result, err := CallMethod(testObj, "Multiply", 3, 4)
	if err != nil {
		t.Fatalf("CallMethod вернул ошибку: %v", err)
	}
	if len(result) == 0 {
		t.Fatalf("CallMethod не вернул результатов")
	}
	expected := 12
	if result[0].Interface() != expected {
		t.Errorf("CallMethod Multiply = %v; want %v", result[0].Interface(), expected)
	}
}

// TestCallMethod_InvalidMethod проверяет попытку вызова несуществующего метода.
func TestCallMethod_InvalidMethod(t *testing.T) {
	testObj := Test{}
	_, err := CallMethod(testObj, "NonExistentMethod")
	if err == nil {
		t.Fatalf("Ожидалась ошибка для несуществующего метода, а получено nil")
	}
	expectedError := "метод не найден"
	if err.Error() != expectedError {
		t.Errorf("Ожидалась ошибка %q, получена %q", expectedError, err.Error())
	}
}

// BenchmarkCallMethod_Greet замеряет производительность динамического вызова метода Greet.
func BenchmarkCallMethod_Greet(b *testing.B) {
	testObj := Test{}
	for i := 0; i < b.N; i++ {
		CallMethod(testObj, "Greet", "World")
	}
}

// BenchmarkCallMethod_Multiply замеряет производительность динамического вызова метода Multiply.
func BenchmarkCallMethod_Multiply(b *testing.B) {
	testObj := Test{}
	for i := 0; i < b.N; i++ {
		CallMethod(testObj, "Multiply", 3, 4)
	}
}
