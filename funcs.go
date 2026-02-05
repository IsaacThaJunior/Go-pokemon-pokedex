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
	fightStats          map[string]int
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

func loadsHPFromPokedex(cfg *config, name string) int {

	pokemon, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("pokemon not in pokedex")
		return 0
	}
	for _, stat := range pokemon.Stats {
		if stat.Stat.Name == "hp" {
			cfg.fightStats[name] = stat.BaseStat
			return stat.BaseStat
		}
	}
	return 0
}

func (c *config) currentHP(name string) int {
	// if we have a stored HP from a previous fight this session, use it
	if hp, ok := c.fightStats[name]; ok {
		return hp
	}

	// otherwise, load from pokedex and store it for this session
	hp := loadsHPFromPokedex(c, name)
	if c.fightStats == nil {
		c.fightStats = make(map[string]int)
	}
	c.fightStats[name] = hp
	return hp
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

	chance := rand.Intn(60)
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
	var firstPokemonName string
	var secondPokemonName string

	if len(args) <= 2 {
		return fmt.Errorf("To run a battle, you must pass the names of 2 Pokemons")
	}
	firstPokemonName = args[1]
	secondPokemonName = args[2]

	// Check that names are in Pokedex
	p1, exists := cfg.pokedex[firstPokemonName]
	if !exists {
		return fmt.Errorf("You havent yet caught %s and so cant battle with it", firstPokemonName)
	}
	p2, exists := cfg.pokedex[secondPokemonName]
	if !exists {
		return fmt.Errorf("You havent yet caught %s and so cant battle with it", secondPokemonName)
	}

	// initialize fightStats map if needed
	if cfg.fightStats == nil {
		cfg.fightStats = make(map[string]int)
	}

	// set up the battle struct
	cfg.battleStruct = &pokeapi.Battle{
		Player: &p1,
		Enemy:  &p2,
	}

	cfg.fight()

	return nil
}

func (c *config) turnOrder() (*pokeapi.PokemonDeets, *pokeapi.PokemonDeets) {
	var playerSpeed int
	var enemySpeed int

	for _, stat := range c.battleStruct.Player.Stats {
		if stat.Stat.Name == "speed" {
			playerSpeed = stat.BaseStat
		}
	}
	for _, stat := range c.battleStruct.Enemy.Stats {
		if stat.Stat.Name == "speed" {
			enemySpeed = stat.BaseStat
		}
	}
	if playerSpeed >= enemySpeed {
		return c.battleStruct.Player, c.battleStruct.Enemy
	}
	return c.battleStruct.Enemy, c.battleStruct.Player
}

func CalculateDamage(attacker, defender *pokeapi.PokemonDeets) int {
	var attackerStrength int
	var defenderStrength int
	for _, stat := range attacker.Stats {
		if stat.Stat.Name == "attack" {
			attackerStrength = stat.BaseStat / 3
		}
	}
	for _, stat := range defender.Stats {
		if stat.Stat.Name == "defense" {
			defenderStrength = stat.BaseStat
		}
	}
	base := max(attackerStrength-defenderStrength/2, 1)
	// TODO: Might later add random factors, STAB, type, crits, etc.
	return base
}

func (c *config) fight() {
	// This will be a loop that runs but will be broken if certain factors are met
	// Get Starting HP of each pokemon
	playerName := c.battleStruct.Player.Name
	enemyName := c.battleStruct.Enemy.Name

	playerHP := c.currentHP(playerName)
	enemyHP := c.currentHP(enemyName)
	for {
		attacker, defender := c.turnOrder()

		// FIRST ATTACK
		dmg := CalculateDamage(attacker, defender)

		fmt.Println(dmg)

		fmt.Printf("%s attacks %s for %d damage!\n", attacker.Name, defender.Name, dmg)
		// All damages connect
		if attacker.Name == playerName {
			enemyHP -= dmg
			if enemyHP <= 0 {
				enemyHP = 0
			}
		} else {
			playerHP -= dmg
			if playerHP <= 0 {
				playerHP = 0
			}
		}
		fmt.Printf("%s HP: %d | %s HP: %d\n", playerName, playerHP, enemyName, enemyHP)

		// check after first hit
		if playerHP <= 0 || enemyHP <= 0 {
			break
		}

		// SECOND ATTACK (other side)
		// swap roles: defender attacks attacker
		dmg = CalculateDamage(defender, attacker)
		fmt.Println("This is the second damage been caused", dmg)
		if defender.Name == playerName {
			enemyHP -= dmg
			if enemyHP < 0 {
				enemyHP = 0
			}
		} else {
			playerHP -= dmg
			if playerHP < 0 {
				playerHP = 0
			}
		}

		fmt.Printf("%s attacks %s for %d damage!\n", defender.Name, attacker.Name, dmg)
		fmt.Printf("%s HP: %d | %s HP: %d\n", playerName, playerHP, enemyName, enemyHP)

		// check after second hit
		if playerHP <= 0 || enemyHP <= 0 {
			break
		}
	}

	// decide winner
	if playerHP <= 0 && enemyHP <= 0 {
		fmt.Println("Both Pokémon fainted! It's a draw!")
	} else if playerHP <= 0 {
		fmt.Printf("%s fainted! %s wins!\n", playerName, enemyName)
	} else {
		fmt.Printf("%s fainted! %s wins!\n", enemyName, playerName)
	}

	// Make sure to assign back the HP to the fightStats map so that it can be updated as the battle goes on
	if c.fightStats == nil {
		c.fightStats = make(map[string]int)
	}
	c.fightStats[playerName] = playerHP
	c.fightStats[enemyName] = enemyHP

}
