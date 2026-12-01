package main

import (
	"strings"
)

func WordCount(s string) map[string]int {
	strSlice := strings.Fields(s)

	m := make(map[string]int)

	for i := 0; i < len(strSlice); i++ {
		count := 0
		for j := 0; j < len(strSlice); j++ {
			if strSlice[i] == strSlice[j] {
				count = count + 1
			}
		}
		m[strSlice[i]] = count
		count = 0
	}

	return m
}

// func main() {
// 	wc.Test(WordCount)
// }
