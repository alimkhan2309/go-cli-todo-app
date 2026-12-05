package wc_test

import (
	//"os"
	//"io"
	//"io/fs"

	"os"
	"path/filepath"
	"testing"

	"github.com/alim/wc"
)

const testFile = "notes.txt"

func TestOpenFile(t *testing.T) {
	// Create a file system and add our test file
	dir := t.TempDir()
	path := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(path, []byte("one two\nthree"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := wc.OpenFile(testFile)
	handleErr(err, t)
	defer f.Close()

	// fmt.Printf("Open File: data: %T\n", f)

}
func TestReadFile(t *testing.T) {
	// filepath.Join(t.TempDir(), testFile)
	data, err := wc.ReadFile(testFile)
	// handleErr(err, t)
	if data == nil {
		t.Fatal(err)
	}
}

func TestGetFileSize(t *testing.T) {
	got := wc.WordCount(testFile)

	if got <= 0 {
		t.Fatal("error")
	}
	want := 3
	compare(got, want, t)
}
func TestLineCount(t *testing.T) {
	got := wc.LineCount(testFile)
	want := 2
	compare(got, want, t)
}

func compare(got, want any, t *testing.T) {
	if got != want {
		t.Errorf("Got: %d, want %d \n", got, want)
	}

}
func handleErr(err error, t *testing.T) {
	if err != nil {
		t.Fatal(err)
	}
}
