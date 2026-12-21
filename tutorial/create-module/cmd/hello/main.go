package main

import (
	"fmt"
	"os"

	"example.com/greetings"
)

func main() {
	name := "Guest"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greetings.Hello(name))
	fmt.Println("Describe name:")
	fmt.Println(greetings.Describe(name))
}
