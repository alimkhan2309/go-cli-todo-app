package wc_test

import (
	"fmt"
	"testing"
	"testing/fstest"

	wc "example.com" // replace with your module path from go.mod
)

func TestReadText(t *testing.T) {
	memFS := fstest.MapFS{
		"note.txt": {Data: []byte("hello")},
	}

	got, err := wc.ReadText(memFS, "note.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}
func TestCountLines(t *testing.T) {
	memFS := fstest.MapFS{
		"notes.txt": {Data: []byte("hello \n\n\n")},
	}

	got, err := wc.CountLines(memFS, "notes.txt")
	want := 3
	fmt.Println(got)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
