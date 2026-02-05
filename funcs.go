package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/isaathajunior/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	execute     func(*config, []string) error
}

type config struct {
	nextLocationURL     *string
	previousLocationURL *string
	pokeapiClient       *pokeapi.Client
	pokedex             map[string]pokeapi.PokemonDeets
	battleStruct        *pokeapi.Battle
}

func (cfg *config) setPokemon(p pokeapi.PokemonDeets) error {
	cfg.pokedex[p.Name] = p
	return savePokedexToFile(cfg, "pokedex.json")
}

// savePokedexToFile saves the current Pokedex to a JSON file.
// It takes a filename as an argument, and saves the Pokedex
// to that file. It returns an error if the file cannot be
// written to.
func savePokedexToFile(cfg *config, filename string) error {
	data, err := json.MarshalIndent(cfg.pokedex, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func loadPokedexFromFile(cfg *config, filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			cfg.pokedex = make(map[string]pokeapi.PokemonDeets)
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &cfg.pokedex)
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
			execute:     commandInspect,
		},

		"pokedex": {
			name:        "pokedex",
			description: "Lists all the Pokemon you've caught so far",
			execute:     commandPokedex,
		},

		"battle": {
			name:        "battle",
			description: "Pits two Pokemons against each other",
			execute:     commandBattle,
		},
	}
}

func cleanInput(input string) []string {
	words := strings.Fields(input)
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.ToLower(strings.Trim(word, ","))
		result = append(result, word)
	}
	return result
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range getCommands() {
		fmt.Printf("%s - %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config, args []string) error {
	locationRes, err := cfg.pokeapiClient.ListLocation(cfg.nextLocationURL)
	if err != nil {
		return err
	}

	cfg.nextLocationURL = locationRes.Next
	cfg.previousLocationURL = locationRes.Previous

	for _, location := range locationRes.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.previousLocationURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	locationRes, err := cfg.pokeapiClient.ListLocation(cfg.previousLocationURL)
	if err != nil {
		return err
	}

	cfg.nextLocationURL = locationRes.Next
	cfg.previousLocationURL = locationRes.Previous

	for _, location := range locationRes.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandExplore(cfg *config, args []string) error {
	var name string
	if len(args) > 1 {
		name = args[1]
	}
	if name == "" {
		return fmt.Errorf("location name is required")
	}

	pokemon, err := cfg.pokeapiClient.GetLocationByName(name)

	if err != nil {
		return err
	}

	for _, encounter := range pokemon.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	var name string
	if len(args) > 1 {
		name = args[1]
	}
	if name == "" {
		return fmt.Errorf("pokemon name is required")
	}

	pokemon, err := cfg.pokeapiClient.GetPokemonByName(name)
	if err != nil {
		return err
	}

	_, ok := cfg.pokedex[pokemon.Name]
	if ok {
		return fmt.Errorf("%s is already in your Pokedex and cant be caught again", pokemon.Name)
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", name)

	chance := rand.Intn(101)
	if chance > calcDifficulty(pokemon.BaseExperience) {
		fmt.Printf("Congratulations! You caught %v!\n", pokemon.Name)
		cfg.setPokemon(pokemon)
	} else {
		fmt.Printf("Oh no! %v escaped!\n", pokemon.Name)
	}
	return nil
}

func calcDifficulty(baseXp int) int {
	difficulty := baseXp / 3

	if difficulty > 70 {
		return 70
	}

	return difficulty
}

func commandInspect(cfg *config, args []string) error {
	var name string
	if len(args) > 1 {
		name = args[1]
	}
	if name == "" {
		return fmt.Errorf("pokemon name is required")
	}

	pokemon, ok := cfg.pokedex[name]
	if !ok {
		return fmt.Errorf("pokemon %s is not in your Pokedex", name)
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args []string) error {

	if len(cfg.pokedex) == 0 {
		fmt.Println("You haven't caught any Pokemon yet.")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokedex {

		fmt.Println("- " + pokemon.Name)
	}
	return nil
}

func commandBattle(cfg *config, args []string) error {
	// Get Pokemons names from user input
	// Call the battle funcs
	var firstPokemonName string
	var secondPokemonName string

	if len(args) <= 2 {
		return fmt.Errorf("To run a battle, you must pass the names of 2 Pokemons")
	}
	firstPokemonName = args[1]
	secondPokemonName = args[2]

	// Check that names are in Pokedex
	firstPokemon, exists := cfg.pokedex[firstPokemonName]
	if !exists {
		return fmt.Errorf("You havent yet caught %s and so cant battle with it", firstPokemonName)
	}
	secondPokemon, exists := cfg.pokedex[secondPokemonName]
	if !exists {
		return fmt.Errorf("You havent yet caught %s and so cant battle with it", secondPokemonName)
	}

	cfg.pokemonBattle(firstPokemon, secondPokemon)

	return nil
}

func (c *config) pokemonBattle(pokeOne, pokeTwo pokeapi.PokemonDeets) error {
	c.battleStruct.Enemy = &pokeOne
	fmt.Println(pokeOne.Name, pokeTwo.Name)
	return nil
}
