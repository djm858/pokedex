package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "   pidgey  pidgeotto   ",
			expected: []string{"pidgey", "pidgeotto"},
		},
		{
			input: "CHARMANDER BuLbASAur pikaCHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Error: Length of cleanInput actual slice does not meet expected.")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Error: %v != %v", word, expectedWord)
			}
		}
	}
}
