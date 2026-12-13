package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Errorf("Ожидалось 10 элементов, но получено %d", len(data))
	}
	for _, value := range data {
		if value <= 0 {
			t.Errorf("Ожидалось положительное значение, но получено %d", value)
		}
	}

	if len(generateRandomElements(0)) != 0 {
		t.Errorf("Ожидалось 0 элементов, но получено %d", len(generateRandomElements(0)))
	}
	if len(generateRandomElements(-5)) != 0 {
		t.Errorf("Ожидалось 0 элементов, но получено %d", len(generateRandomElements(-5)))
	}
}

func TestMaximum(t *testing.T) {
	if maximum([]int{}) != 0 {
		t.Errorf("Ожидалось 0 для пустого среза, но получено %d", maximum([]int{}))
	}
	if maximum([]int{-1, -3, -2}) != -1 {
		t.Errorf("Ожидалось -1 для отрицательных чисел, но получено %d", maximum([]int{-1, -3, -2}))
	}
	if maximum([]int{5}) != 5 {
		t.Errorf("Ожидалось 5 для среза с одним элементом, но получено %d", maximum([]int{5}))
	}
	if maximum([]int{3, 10, 7, 2}) != 10 {
		t.Errorf("Ожидалось 10 для среза с разными числами, но получено %d", maximum([]int{3, 10, 7, 2}))
	}
	if maximum([]int{5, 5, 5}) != 5 {
		t.Errorf("Ожидалось 5 для среза с одинаковыми числами, но получено %d", maximum([]int{5, 5, 5}))
	}
}

func TestMaxChunks(t *testing.T) {
	if maxChunks([]int{}) != 0 {
		t.Errorf("Ожидалось 0 для пустого среза, но получено %d", maxChunks([]int{}))
	}
	if maxChunks([]int{1, 3, 2, 6}) != 6 {
		t.Errorf("Ожидалось 6 для среза с разными числами, но получено %d", maxChunks([]int{1, 3, 2, 6}))
	}
	if maxChunks([]int{5}) != 5 {
		t.Errorf("Ожидалось 5 для среза с одним элементом, но получено %d", maxChunks([]int{5}))
	}
	if maxChunks([]int{4, 2, 9, 3, 5, 7, 1, 6, 8, 0}) != 9 {
		t.Errorf("Ожидалось 9 для среза с разными числами, но получено %d", maxChunks([]int{4, 2, 9, 3, 5, 7, 1, 6, 8, 0}))
	}
}