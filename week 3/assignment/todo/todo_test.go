package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadInput(t *testing.T) {
	input := strings.NewReader("hello")
	scanner := bufio.NewScanner(input)
	got, _ := ReadInput(*scanner)
	want := "hello"
	assertString(t, got, want)

}

func TestAdd(t *testing.T) {
	todolist := make(Todolist)
	todolist.Add("clean")
	// fmt.Println(todolist)
}

func TestDisectCommandExpression(t *testing.T) {
	got, _ := disectCommandExpression("add task1")
	want := []string{"add", "task1"}
	asserString(t, got, want)
}
func asserString(t *testing.T, got, want []string) {
	if len(got) != len(want) {
		t.Fatalf("Not the same size: got: %q, got: %q \n", got, want)
	}
	for i := 0; i < len(want); i++ {
		if got[i] != want[i] {
			t.Fatalf("Not the same: got: %q, want: %q \n", got, want)
		}
	}

}

func assertString(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("did not match: got: %q, want %q", got, want)
	}
}
