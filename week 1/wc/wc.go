package wc

// Open file
// count lines
// count words
// count bytes

import (
	"io/fs"
)

// Takes name of file, returns it's data
func ReadText(fsys fs.FS, name string) (string, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return "", err
	}
	return string(data), err
}

func CountLines(fsys fs.FS, name string) (int, error) {
	data, err := ReadText(fsys, name)
	var count int
	for _, d := range data {
		if d == '\n' {
			count++
		}
	}
	return count, err
}
