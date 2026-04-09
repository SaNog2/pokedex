package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Multiple spaces",
			input:    "   hello   world",
			expected: []string{"hello", "world"},
		}, {
			name:     "lowercase input",
			input:    "Charmander PIKACHU",
			expected: []string{"charmander", "pikachu"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := cleanInput(c.input)
			for i := range actual {
				if actual[i] != c.expected[i] {
					t.Fatalf("expected: %v got: %v", c.expected, actual)
				}
			}
		})
	}
}
