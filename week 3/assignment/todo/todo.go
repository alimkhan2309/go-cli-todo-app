package main

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

var ErrCouldNotFindCommand = errors.New("could not find command")
var ErrAddTaskExists = errors.New("add: Can't add, item already exists")

type Task struct {
	name      string
	completed bool
}
type Todolist map[string]Task

func ReadInput(scanner bufio.Scanner) (text string, err error) {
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

func (t Todolist) Add(item string) error {
	newTask := Task{item, false}
	_, ok := t[item]
	if ok {
		return ErrAddTaskExists
	}
	t[item] = newTask
	return nil
}

func (t Todolist) List() string {
	returnString := "\n"
	// want := "\n" +
	// 	"[O] clean\n" +
	// 	"[X] cook\n" +
	// 	"[O] read\n"
	for _, v := range t {
		c := "O"
		if v.completed {
			c = "X"
		}
		returnString += fmt.Sprintf("[%v] %v\n", c, v.name)
	}
	fmt.Println("returnString:")
	fmt.Println(returnString)
	return returnString
}
