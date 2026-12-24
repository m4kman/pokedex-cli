package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " hi arsh ",
			expected: []string{"hi", "arsh"},
		},
		{
			input:    "leARnING go   LANG",
			expected: []string{"learning", "go", "lang"},
		},
		{
			input:    "   clean text",
			expected: []string{"clean", "text"},
		},
		{
			input:    " need    to    finish thIS SOOn     ",
			expected: []string{"need", "to", "finish", "this", "soon"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("case failed. actual: %s, expected: %v", actual, c.expected)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if expectedWord != word {
				t.Errorf("case failed. word: %s, expected: %v", word, expectedWord)
			}

		}
	}
}
