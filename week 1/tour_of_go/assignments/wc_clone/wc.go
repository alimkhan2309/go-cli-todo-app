package main

import (
	"fmt"
	"io"
	"os"
	// "bufio"
)

func main() {
	file, err := os.Open("file.txt")
	if err != nil {
		fmt.Println("error opening file: ", err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("error reading file: ", err)
		return
	}

	fmt.Println(string(data))
	// fmt.Printf("Byte Size: %d", sizeInt)
}
