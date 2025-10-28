package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Please input string:")

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		text := scanner.Text()
		fmt.Println("You entered text:", text)
		fmt.Printf("Count of entered string: %d", len(text))
	}

}
