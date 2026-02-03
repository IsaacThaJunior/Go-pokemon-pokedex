package main

import (
	"fmt"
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

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range getCommands() {
		fmt.Printf("%s - %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config) error {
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

func commandMapb(cfg *config) error {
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
