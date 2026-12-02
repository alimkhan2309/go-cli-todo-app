/*
Exercise: Maps
Implement WordCount. It should return a map of the counts of each “word” in the string s.
The wc.Test function runs a test suite against the provided function and prints success or failure.

You might find strings.Fields helpful.
*/
package wc

import (
	// "fmt"
	"strings"
)

// "foo bar foo yeet yaya AAA bar AAA"

func WordCount(s string) map[string]int {
	// Init returned map
	m := make(map[string]int)

	// Divide string into a slice
	sliced := strings.Fields(s)

	for i := 0; i < len(sliced); i++ {
		// Check if Key exists in our map,
		word := sliced[i]
		_, exists := m[word]
		if exists {
			// increase it's count
			m[word] += 1
		} else {
			// If it doesn't, add it
			m[word] = 1
		}
	}
	return m
}
func WordCount2(s string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(s) {
		counts[word]++
	}
	return counts
}
