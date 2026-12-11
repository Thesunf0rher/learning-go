package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter a string: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	// Trim trailing newline/carriage return, then normalize case for matching.
	cleaned := strings.ToLower(strings.TrimSpace(input))

	if strings.HasPrefix(cleaned, "i") &&
		strings.HasSuffix(cleaned, "n") &&
		strings.Contains(cleaned, "a") {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not Found!")
	}
}
