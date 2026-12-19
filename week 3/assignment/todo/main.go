package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter command: ")
	got, _ := ReadInput(*scanner)
	fmt.Println(got)
}
