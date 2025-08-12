package sortodd

import (
	"slices"
	"testing"
)

func TestSortOdds(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "classic array",
			input:    []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
			expected: []int{1, 8, 3, 6, 5, 4, 7, 2, 9, 0},
		},
		{
			name:     "array of even numbers only",
			input:    []int{2, 4, 6, 8, 0},
			expected: []int{2, 4, 6, 8, 0},
		},
		{
			name:     "array of only odd ones",
			input:    []int{9, 7, 5, 3, 1},
			expected: []int{1, 3, 5, 7, 9},
		},
		{
			name:     "empty array",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "один элемент нечётный",
			input:    []int{5},
			expected: []int{5},
		},
		{
			name:     "already sorted array",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{1, 2, 3, 4, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			SelectionSortOdds(arr)

			if !slices.Equal(arr, tt.expected) {
				t.Errorf("selectionSortOdds() = %v; expected %v", arr, tt.expected)
			}
		})
	}
}
