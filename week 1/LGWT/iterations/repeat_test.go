package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("Checking two strings", func(t *testing.T) {
		repeated, _ := Repeat("a")
		expected, _ := "aaaaa", 5
		assertCorrectString(t, repeated, expected)
	})
	t.Run("Checking count", func(t *testing.T) {
		_, repeatedCount := Repeat("a")
		_, expectedCount := "aaaaa", 5
		assertCorrectCount(t, repeatedCount, expectedCount)
	})
}
func assertCorrectString(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
func assertCorrectCount(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}
func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a")
	}
}

func ExampleRepeat() {
	sum, _ := Repeat("a")
	fmt.Println(sum)
	// output 'aaaaa'
}
