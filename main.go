package main

import (
	"bufio"
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	execute     func() error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			execute:     commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			execute:     commandHelp,
		},
	}
}

func main() {
	// This is a placeholder for the main function.
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanned := scanner.Scan()

		if scanned {
			userText := scanner.Text()

			if command, ok := getCommands()[userText]; !ok {
				fmt.Println("Unknown command:", userText)
			} else {
				err := command.execute()
				if err != nil {
					fmt.Println(err)
				}
			}

		}
	}
}
