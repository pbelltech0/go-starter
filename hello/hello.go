package main

import (
	"fmt"
	"starter.com/greetings"
)

func main() {
	// Get a greeting message and print it.
	message := greetings.Hello("Kobe")
	fmt.Println(message)
}
