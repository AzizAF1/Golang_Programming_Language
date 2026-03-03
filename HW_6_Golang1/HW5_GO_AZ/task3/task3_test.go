package task3

import (
	"reflect"
	"testing"
)

func TestSortByName(t *testing.T) {
	users := []User{
		{"aziz", 30},
		{"anton", 25},
		{"alan", 35},
		{"atrem", 20},
	}
	SortByName(users)
	expected := []User{
		{"alan", 35},
		{"anton", 25},
		{"atrem", 20},
		{"aziz", 30},
	}
	if !reflect.DeepEqual(users, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, users)
	}
}

func TestSortByAge(t *testing.T) {
	users := []User{
		{"aziz", 30},
		{"anton", 25},
		{"alan", 35},
		{"atrem", 20},
	}
	SortByAge(users)
	expected := []User{
		{"atrem", 20},
		{"anton", 25},
		{"aziz", 30},
		{"alan", 35},
	}
	if !reflect.DeepEqual(users, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, users)
	}
}

func BenchmarkSortByName(b *testing.B) {
	users := []User{
		{"aziz", 30},
		{"anton", 25},
		{"alan", 35},
		{"atrem", 20},
	}
	for i := 0; i < b.N; i++ {
		// копируем срез, чтобы каждая итерация сортировала несортированный набор
		temp := make([]User, len(users))
		copy(temp, users)
		SortByName(temp)
	}
}

func BenchmarkSortByAge(b *testing.B) {
	users := []User{
		{"aziz", 30},
		{"anton", 25},
		{"alan", 35},
		{"atrem", 20},
	}
	for i := 0; i < b.N; i++ {
		temp := make([]User, len(users))
		copy(temp, users)
		SortByAge(temp)
	}
}
