package main

import (
	"testing"
)

func TestCleanInput(t *testing.T)  {
	cases := []struct{
		input string
		expected []string
	}{
		{
			input: "   anal katarina   putita seexy",
			expected: []string{"anal","katarina","putita","seexy"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Longitud no coincide: se esperaban %d palabras, se obtuvieron %d para el input '%s'", len(c.expected), len(actual), c.input)
			continue // Saltamos al siguiente caso si la longitud falla para evitar pánicos por índice
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Error en el índice %d: se esperaba '%s', se obtuvo '%s' para el input '%s'", i, expectedWord, word, c.input)
			}
		}
	}
}