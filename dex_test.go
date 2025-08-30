package main

import (
	"testing"
)

var cases = []struct {
	input    string
	expected []string
}{
	{
		input:    "  hello world  ",
		expected: []string{"hello", "world"},
	},
	{
		input:    "foo,bar;baz",
		expected: []string{"foo", "bar", "baz"},
	},
}

func TestCleanInput(t *testing.T) {
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		if len(actual) != len(c.expected) {
			t.Errorf("For input '%s', expected length %d but got %d", c.input, len(c.expected), len(actual))
		}

		// Iterate over the actual slice and compare each element with the expected slice
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			if word != expectedWord {
				t.Errorf("For input '%s', expected word '%s' but got '%s' at index %d", c.input, expectedWord, word, i)
			}
		}
	}
}
