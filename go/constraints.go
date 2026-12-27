package main

// Number — ограничение для числовых типов.
// Тильда ~ включает производные типы (например, type MyInt int).
type Number interface {
	~int | ~int64 | ~float64
}

// Sum суммирует элементы среза чисел.
func Sum[T Number](items []T) T {
	var total T
	for _, item := range items {
		total += item
	}
	return total
}
