package wc

// Open file
// count lines
// count words
// count bytes

import (
	//"io/fs"
	"errors"
	"os"
	"strings"
)

type MyFile struct {
	Count int
}

// func (f *MyFile) Read(b []byte) (n int, err error) {
// 	for i,_ := range stream {
// 		byte[i] =
// 	}

//		return n, err
//	}
type FileErr struct {
	msg string
}

func OpenFile(filename string) (*os.File, error) {
	file, err := os.Open(filename)

	if err != nil {
		return nil, errors.New("Failed to open file")
	}
	return file, err
}

func ReadFile(filename string) ([]byte, error) {
	file, err := OpenFile(filename)
	if err != nil {
		return nil, errors.New("Failed to read file")
	}
	data := make([]byte, 100)
	_, err = file.Read(data)
	// fmt.Printf("ReadFile: count: %d\n", count)
	// getSize := func() int {
	// 	return count
	// }
	return data, err
}

func WordCount(filename string) int {
	data, _ := ReadFile(filename)
	str := string(data)
	stringSplice := strings.Split(str, " ")
	return len(stringSplice)
}

func LineCount(filename string) int {
	data, _ := ReadFile(filename)
	str := string(data)
	stringSplice := strings.Split(str, "\r\n")
	// fmt.Printf("LineCount: %q \n", stringSplice)
	//fmt.Println(len(stringSplice))
	return len(stringSplice)
}

// Takes name of file, returns it's data
// func ReadText(fsys fs.FS, name string) (string, error) {
// 	data, err := fs.ReadFile(fsys, name)
// 	if err != nil {
// 		return "", err
// 	}
// 	return string(data), err
// }

// func CountLines(fsys fs.FS, name string) (int, error) {
// 	data, err := ReadText(fsys, name)
// 	var count int
// 	for _, d := range data {
// 		if d == '\n' {
// 			count++
// 		}
// 	}
// 	return count, err
// }
