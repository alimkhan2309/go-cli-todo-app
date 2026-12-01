package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Kirk")
	want := "Hello, Kirk"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
