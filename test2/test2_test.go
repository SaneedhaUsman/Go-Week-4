package mathutils

import "testing"

func TestAdd(t *testing.T) {

	tests := []struct {
		name string
		a, b int

		expected int
	}{
		{"Positive numbers", 2, 3, 5},
		{"Negative numbers", -2, -6, -8},
		{"With zero", 0, 5, 5},
		{"Mixed numbers", 5, -6, -1},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {

			result := Add(tt.a, tt.b)

			if result != tt.expected {

				t.Errorf("Add %d + %d = %d; want %d", tt.a, tt.b, result, tt.expected)

			}
		})

	}

}
