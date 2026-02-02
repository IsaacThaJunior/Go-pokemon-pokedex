package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{

		{
			input:    "charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {

		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Fatalf("expected %d words, got %d", len(c.expected), len(actual))

		}

		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("for input %q, expected %q at index %d, got %q", c.input, c.expected[i], i, actual[i])
			}
		}
	}

}
