package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/isaathajunior/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	execute     func(*config, string) error
}

type config struct {
	nextLocationURL     *string
	previousLocationURL *string
	pokeapiClient       *pokeapi.Client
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
		"map": {
			name:        "map",
			description: "Displays a list of locations from the PokeAPI",
			execute:     commandMap,
		},

		"mapb": {
			name:        "mapb",
			description: "Displays the previous list of locations from the PokeAPI",
			execute:     commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location by its Name",
			execute:     commandExplore,
		},
	}
}

func main() {
	// This is a placeholder for the main function.
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{
		pokeapiClient: pokeapi.NewClient(
			10*time.Second,
			5*time.Second,
		),
	}

	for {
		fmt.Print("Pokedex > ")
		scanned := scanner.Scan()

		if scanned {
			userText := scanner.Text()
			newOne := strings.Fields(userText)

			if command, ok := getCommands()[newOne[0]]; !ok {
				fmt.Println("Unknown command:", userText)
			} else {
				var arg string
				if len(newOne) > 1 {
					arg = newOne[1]
				}
				err := command.execute(cfg, arg)
				if err != nil {
					fmt.Println(err)
				}
			}

		}
	}
}
