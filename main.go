package main

import (
	"fmt"
	"time"

	"github.com/chzyer/readline"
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
	pokedex             map[string]pokeapi.PokemonDeets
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

		"catch": {
			name:        "catch",
			description: "Takes the name of a Pokemon as argument and simulates catching it",
			execute:     commandCatch,
		},

		"inspect": {
			name:        "inspect",
			description: "Prints the name, height, stats and type of the Pokemon",
			execute:     commandExec,
		},

		"pokedex": {
			name:        "pokedex",
			description: "Lists all the Pokemon you've caught so far",
			execute:     commandPokedex,
		},
	}
}

func main() {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "Pokedex > ",
		InterruptPrompt: "^C",
	})

	if err != nil {
		panic(err)
	}
	defer rl.Close()

	cfg := &config{
		pokeapiClient: pokeapi.NewClient(
			10*time.Second,
			1*time.Hour,
		),
		pokedex: make(map[string]pokeapi.PokemonDeets),
	}

	for {
		line, err := rl.Readline()
		if err != nil { // io.EOF
			fmt.Println("Exiting Pokedex...")
			break
		}
		userText := cleanInput(line)
		if len(userText) == 0 {
			continue
		}

		if command, ok := getCommands()[userText[0]]; !ok {
			fmt.Println("Unknown command:", userText)
		} else {
			var arg string
			if len(userText) > 1 {
				arg = userText[1]
			}
			err := command.execute(cfg, arg)
			if err != nil {
				fmt.Println(err)
			}
		}

	}
}
