package concurrency //suppose to be main

import (
	"fmt"
	"time"
)

func main() {
	jobs := make(chan string, 2)
	done := make(chan bool)

	jobs <- "task-1"
	jobs <- "task-2"
	close(jobs)

	go func() {
		for job := range jobs {
			fmt.Println("Process:", job)
			time.Sleep(100 * time.Millisecond)
		}
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("All tasks complete.")
	case <-time.After(1 * time.Second):
		fmt.Println("Time limit reached.")
	}
}
