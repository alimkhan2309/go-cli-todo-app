package main

import (
	"fmt"
	"io"
	"os"
)

func Countdown(out io.Writer, sleeper Sleeper) {
	countFrom := 3
	finalWord := "Go!"

	for i := countFrom; i > 0; i-- {
		fmt.Fprintln(out, i)
		sleeper.Sleep()
	}
	fmt.Fprint(out, finalWord)
}

func main() {
	sleeper := &DefaultSleeper{}
	Countdown(os.Stdout, sleeper)
}
