package wc

import (
	"maps"
	"testing"
)

var testString = "foo bar foo yeet yaya AAA bar AAA AAA"
var expected = map[string]int{
	"foo":  2,
	"bar":  2,
	"yeet": 1,
	"yaya": 1,
	"AAA":  3,
}

func TestWordCount(t *testing.T) {
	got := WordCount(testString)
	want := expected
	if !maps.Equal(got, want) {
		t.Errorf("got: %v \nwant: %v\n", got, want)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		WordCount(testString)
	}
}
func BenchmarkRepeat1(b *testing.B) {
	for b.Loop() {
		WordCount2(testString)
	}
}
