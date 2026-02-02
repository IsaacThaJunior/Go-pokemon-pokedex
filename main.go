package main

import (
	"fmt"
	"strings"
)

func main() {
	// This is a placeholder for the main function.
	fmt.Println("Hello, World!")
	cleanInput("  hello  world  ")
}

func cleanInput(input string) []string {
	words := strings.Fields(input)
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.ToLower(strings.Trim(word, ","))
		result = append(result, word)
	}
	fmt.Printf("Here is the result: %v\n", result)
	return result
}
