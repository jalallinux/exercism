package hello

import (
	"fmt"
	"os"

	"rsc.io/quote"
)

func main() {

	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Printf("Hello, %s!\n", name)

	fmt.Println(quote.Glass())
	fmt.Println(quote.Opt())
}
