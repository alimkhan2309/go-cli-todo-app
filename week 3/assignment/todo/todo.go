package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrCouldNotFindCommand = errors.New("could not find command")

type Todolist map[string]bool

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter command: ")
	got, _ := ReadInput(*scanner)
	fmt.Println(got)
}

func ReadInput(scanner bufio.Scanner) (text string, err error) {

	// scanner.Scan()
	if scanner.Scan() {
		text = scanner.Text()
		err = nil
	}
	if scanErr := scanner.Err(); scanErr != nil {
		err = scanErr
		text = "ERRRRRRRRRRRRRRR"
	}
	return
}

func (t *Todolist) EvaluateCommandExpression(commandExpression string) (err error) {
	// split command into array
	commands, err := disectCommandExpression(commandExpression)
	switch commands[0] {
	case "add":
		t.Add(commands[1])
	default:
		err = ErrCouldNotFindCommand
	}
	return
}

func disectCommandExpression(commandExpression string) (arr []string, err error) {
	arr = strings.Split(commandExpression, " ")
	return
}

func (t Todolist) Add(item string) {
	t[item] = false
}
