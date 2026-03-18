package main

import (
	"testing"
)

type testCase[T any] struct {
	input    T
	expected []T
}

func TestCleanInput(t *testing.T) {
	cases := []testCase[string]{
		{
			input:    "   hello   world  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf(`
			Expected: %v

			Actual: %v

			TEST FAILED.
			`, c.expected, actual)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf(`
			Expected: %v

			Actual: %v

			TEST FAILED.
			`, expectedWord, word)
			}

		}
	}
}
