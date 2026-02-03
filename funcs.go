package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func cleanInput(input string) []string {
	words := strings.Fields(input)
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.ToLower(strings.Trim(word, ","))
		result = append(result, word)
	}
	return result
}

func commandExit(cfg *config, name string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, name string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range getCommands() {
		fmt.Printf("%s - %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config, name string) error {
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

func commandMapb(cfg *config, name string) error {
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

func commandExplore(cfg *config, name string) error {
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

func commandCatch(cfg *config, name string) error {

	if name == "" {
		return fmt.Errorf("pokemon name is required")
	}

	pokemon, err := cfg.pokeapiClient.GetPokemonByName(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", name)

	chance := rand.Intn(101)
	if chance > calcDifficulty(pokemon.BaseExperience) {
		fmt.Printf("Congratulations! You caught %v!\n", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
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
