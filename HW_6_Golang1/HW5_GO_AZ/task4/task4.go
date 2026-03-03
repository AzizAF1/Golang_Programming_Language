// Package task4 предоставляет функциональность для динамического вызова методов с использованием reflection.
package task4

import (
	"errors"
	"reflect"
)

// CallMethod динамически вызывает метод объекта по его имени с указанными аргументами.
// Возвращает срез reflect.Value с результатами вызова или ошибку, если метод не найден.
//
// Параметры:
//   - obj: объект, на котором производится вызов метода.
//   - methodName: имя метода для вызова.
//   - args: аргументы, передаваемые методу.
//
// Возвращаемые значения:
//   - Срез reflect.Value с результатами вызова метода.
//   - Ошибка, если метод не найден.
func CallMethod(obj interface{}, methodName string, args ...interface{}) ([]reflect.Value, error) {
	v := reflect.ValueOf(obj)
	method := v.MethodByName(methodName)
	if !method.IsValid() {
		return nil, errors.New("метод не найден")
	}

	in := make([]reflect.Value, len(args))
	for i, arg := range args {
		in[i] = reflect.ValueOf(arg)
	}

	result := method.Call(in)
	return result, nil
}

// Test — пример структуры для демонстрации динамических вызовов методов.
type Test struct{}

// Greet возвращает приветственное сообщение для указанного имени.
func (t Test) Greet(name string) string {
	return "Hello, " + name
}

// Multiply возвращает произведение двух чисел.
func (t Test) Multiply(a, b int) int {
	return a * b
}
