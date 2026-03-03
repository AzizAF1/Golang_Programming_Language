// Package task3 предоставляет функции для сортировки списка пользователей по имени или возрасту.
package task3

import "sort"

// User представляет пользователя с именем и возрастом.
type User struct {
	// Name — имя пользователя.
	Name string
	// Age — возраст пользователя.
	Age int
}

// ByName используется для сортировки пользователей по имени.
type ByName []User

// Len возвращает количество пользователей.
func (u ByName) Len() int { return len(u) }

// Swap меняет местами двух пользователей.
func (u ByName) Swap(i, j int) { u[i], u[j] = u[j], u[i] }

// Less сравнивает имена двух пользователей.
func (u ByName) Less(i, j int) bool { return u[i].Name < u[j].Name }

// ByAge используется для сортировки пользователей по возрасту.
type ByAge []User

// Len возвращает количество пользователей.
func (u ByAge) Len() int { return len(u) }

// Swap меняет местами двух пользователей.
func (u ByAge) Swap(i, j int) { u[i], u[j] = u[j], u[i] }

// Less сравнивает возраст двух пользователей.
func (u ByAge) Less(i, j int) bool { return u[i].Age < u[j].Age }

// SortByName сортирует срез пользователей по имени в порядке возрастания.
func SortByName(users []User) {
	sort.Sort(ByName(users))
}

// SortByAge сортирует срез пользователей по возрасту в порядке возрастания.
func SortByAge(users []User) {
	sort.Sort(ByAge(users))
}
