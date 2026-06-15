package main

import (
	"fmt"
	"testing"
)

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
			input:    " This is a *text* about a man, who lost his way in the world",
			expected: []string{"this", "is", "a", "*text*", "about", "a", "man,", "who", "lost", "his", "way", "in", "the", "world"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hElLo wOrLD",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    " ",
			expected: []string{},
		},
		{
			input:    "	hello\nworld",
			expected: []string{"hello", "world"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			fmt.Printf("given: %v", c.input)
			fmt.Printf("actual length: %v, expected: %v", len(actual), len(c.expected))
			t.Errorf("Lengths of input and expected arrays do not match")
			t.Fail()
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				fmt.Printf("word: %s, expected: %s", word, expectedWord)
				t.Errorf("Words at %v index do not match", i)
				t.Fail()
			}
		}
	}
}
