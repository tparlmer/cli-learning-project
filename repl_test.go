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
			input: " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input: "fizz buzz",
			expected: []string{"fizz", "buzz"},
		},
		{
			input: "Long live the Don",
			expected: []string{"long", "live", "the", "don"},
		},
		// Add more test cases
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		if len(actual) != len(c.expected) {
			t.Errorf("got %v, expected %v", actual, c.expected)
			continue
		}
		// If they don't match, use t.Errorf to print an error message
		// and fail the test
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("got %v, expected %v", word, expectedWord)
			}
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error
			// and fail the test
		}
	}
}
