package main

// Пишите тесты в этом файле

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест с размером 0
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Ожидался пустой слайс для размера 0, получена длина %d", len(result))
	}

	// Тест с положительным размером
	size := 100
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Ожидалась длина %d, получено %d", size, len(result))
	}

	// Проверка, что все элементы неотрицательные
	for i, v := range result {
		if v < 0 {
			t.Errorf("Элемент с индексом %d отрицательный: %d", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	// Тест с пустым слайсом
	if max := maximum([]int{}); max != 0 {
		t.Errorf("Ожидался 0 для пустого слайса, получено %d", max)
	}

	// Тест с одним элементом
	if max := maximum([]int{42}); max != 42 {
		t.Errorf("Ожидалось 42, получено %d", max)
	}

	// Тест с несколькими элементами
	testCases := []struct {
		name     string
		data     []int
		expected int
	}{
		{"возрастающие", []int{1, 2, 3, 4, 5}, 5},
		{"убывающие", []int{5, 4, 3, 2, 1}, 5},
		{"неотсортированные", []int{3, 7, 2, 9, 1, 5}, 9},
		{"с отрицательными", []int{-5, -2, -10, -1}, -1},
		{"все равны", []int{7, 7, 7, 7}, 7},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if result := maximum(tc.data); result != tc.expected {
				t.Errorf("Ожидалось %d, получено %d", tc.expected, result)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	// Тест с пустым слайсом
	if max := maxChunks([]int{}); max != 0 {
		t.Errorf("Ожидался 0 для пустого слайса, получено %d", max)
	}

	// Тест с одним элементом
	if max := maxChunks([]int{100}); max != 100 {
		t.Errorf("Ожидалось 100, получено %d", max)
	}

	// Тест с маленьким слайсом (меньше чем CHUNKS)
	data := []int{5, 2, 8, 1, 9, 3}
	if max := maxChunks(data); max != 9 {
		t.Errorf("Ожидалось 9, получено %d", max)
	}

	// Тест с большим слайсом
	data = make([]int, 1000)
	for i := range data {
		data[i] = i
	}
	if max := maxChunks(data); max != 999 {
		t.Errorf("Ожидалось 999, получено %d", max)
	}

	// Тест, что maxChunks возвращает тот же результат, что и maximum
	size := 10000
	testData := generateRandomElements(size)
	expected := maximum(testData)
	result := maxChunks(testData)
	if result != expected {
		t.Errorf("maxChunks(%d) = %d, но maximum() = %d", size, result, expected)
	}
}
