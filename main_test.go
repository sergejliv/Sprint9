package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест с нулевым размером
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Expected empty slice for size 0, got %v", result)
	}

	// Тест с положительным размером
	size := 100
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Expected slice of size %d, got %d", size, len(result))
	}

	// Проверяем, что все числа положительные
	for i, num := range result {
		if num < 0 {
			t.Errorf("Negative number found at index %d: %d", i, num)
		}
	}
}

func TestMaximum(t *testing.T) {
	// Тест с пустым слайсом
	if max := maximum([]int{}); max != 0 {
		t.Errorf("Expected 0 for empty slice, got %d", max)
	}

	// Тест с одним элементом
	if max := maximum([]int{42}); max != 42 {
		t.Errorf("Expected 42, got %d", max)
	}

	// Тест с несколькими элементами
	if max := maximum([]int{1, 3, 2}); max != 3 {
		t.Errorf("Expected 3, got %d", max)
	}

	// Тест с отрицательными числами
	if max := maximum([]int{-5, -1, -3}); max != -1 {
		t.Errorf("Expected -1, got %d", max)
	}
}

func TestMaxChunks(t *testing.T) {
	// Тест с пустым слайсом
	if max := maxChunks([]int{}); max != 0 {
		t.Errorf("Expected 0 for empty slice, got %d", max)
	}

	// Тест с одним элементом
	if max := maxChunks([]int{42}); max != 42 {
		t.Errorf("Expected 42, got %d", max)
	}

	// Тест с несколькими элементами (меньше чем CHUNKS)
	if max := maxChunks([]int{1, 3, 2}); max != 3 {
		t.Errorf("Expected 3, got %d", max)
	}

	// Тест с большим количеством элементов
	data := make([]int, 100)
	for i := 0; i < 100; i++ {
		data[i] = i
	}
	if max := maxChunks(data); max != 99 {
		t.Errorf("Expected 99, got %d", max)
	}
}

// Пишите тесты в этом файле
