package main

import (
	"bufio"
	"fmt"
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
	t.Run("Block test", func(tb *testing.T) {
		taskList := make(Todolist)
		taskList.Add("clean")
		taskList.Add("cook")
		taskList.Add("read")
		want := Todolist{
			"clean": {"clean", false},
			"cook":  {"cook", false},
			"read":  {"read", false},
		}
		assertTodolist(t, taskList, want)
	})
	t.Run("Add task", func(tb *testing.T) {
		want := Task{"clean", false}
		todolist.Add("clean")
		got, ok := todolist["clean"]
		if !ok {
			t.Fatalf("did not add? got:%+v, want:%+v", got, want)
		}
		// fmt.Println(todolist)
		assertTask(t, got, want)

	})
	t.Run("Add task alr exists", func(tb *testing.T) {
		todolist.Add("First")
		err := todolist.Add("First")
		if err == nil {
			t.Fatal("Did not failed when should've")
		}
		assertError(t, err, ErrAddTaskExists)
	})
}

func TestList(t *testing.T) {
	taskList := Todolist{
		"clean": {"clean", false},
		"cook":  {"cook", true},
		"read":  {"read", false},
	}
	want := "\n" +
		"[O] clean\n" +
		"[X] cook\n" +
		"[O] read\n"
	got := taskList.List()
	fmt.Println(want)
	assertString(t, got, want)
}
func TestDisectCommandExpression(t *testing.T) {
	got, _ := disectCommandExpression("add task1")
	want := []string{"add", "task1"}
	assertStringArr(t, got, want)
}
func assertStringArr(t *testing.T, got, want []string) {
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
func assertTodolist(t *testing.T, got, want Todolist) {
	if len(got) != len(want) {
		t.Fatalf("Failed, not same size got:%+v, want:%+v \n", got, want)
	}
	// Iterate want
	// compare map keys
	// compare map value (Tasks)
	for i, _ := range want {
		assertTask(t, got[i], want[i])
	}
}
func assertError(t *testing.T, got, want error) {
	t.Helper()
	if got != want {
		t.Errorf("Error: got: %q, want: %q", got, want)
	}
}

func assertTask(t *testing.T, got, want Task) {
	t.Helper()
	if got.name != want.name {
		t.Fatalf("Different tasks got:%+v, want:%+v \n", got, want)
	}
}
