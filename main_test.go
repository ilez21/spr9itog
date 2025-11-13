package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"small size", 10},
		{"medium size", 1000},
		{"large size", 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if len(result) != tt.size {
				t.Errorf("generateRandomElements(%d) returned slice of length %d, expected %d",
					tt.size, len(result), tt.size)
			}

			for i, num := range result {
				if num < 0 {
					t.Errorf("generateRandomElements(%d) returned negative number at index %d: %d",
						tt.size, i, num)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all same", []int{7, 7, 7, 7}, 7},
		{"with zero", []int{0, 3, 1}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2, 8, 4, 6, 7}, 9},
		{"all same", []int{7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"exactly 8 elements", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"less than 8 elements", []int{1, 2, 3}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaximumConsistency(t *testing.T) {
	data := generateRandomElements(1000)

	max1 := maximum(data)
	max2 := maxChunks(data)

	if max1 != max2 {
		t.Errorf("maximum() = %d, maxChunks() = %d, expected same results", max1, max2)
	}
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1000000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1000000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
