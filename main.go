package main

import (
	"fmt"
	"time"

	"github.com/chzyer/readline"
	"github.com/isaathajunior/pokedex/internal/pokeapi"
)

const pokedexFile = "pokedex.json"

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
	}
	err = loadPokedexFromFile(cfg, pokedexFile)
	if err != nil {
		fmt.Println("Error loading Pokedex:", err)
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
