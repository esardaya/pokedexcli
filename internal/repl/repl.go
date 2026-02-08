// Package repl provides the repl processing function
package repl

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/esardaya/pokedexcli/internal/pokeapi"
)

var (
	commands    map[string]cliCommand
	configCache map[string]*config // Accessing a map's value (configCache[key]) returns a COPY of the value (if it's not a ponter)
	caught      map[string]pokeapi.Pokemon
)

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Get help for using the Pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "List the next location areas",
			callback:    commandMap,
			cacheKey:    "map",
		},
		"mapb": {
			name:        "mapb",
			description: "List the previous location areas",
			callback:    commandMapb,
			cacheKey:    "map",
		},
		"explore": {
			name:        "explore",
			description: "Explore an area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon you have caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows all Pokemon you have caught",
			callback:    commandPokedex,
		},
	}
	configCache = make(map[string]*config)
	caught = make(map[string]pokeapi.Pokemon)
}

func Process(text string) error {
	cleaned := cleanInput(text)
	if len(cleaned) == 0 {
		return errors.New("you must type a command")
	}

	cmd := cleaned[0]
	command, ok := commands[cmd]
	if ok {
		return command.callback(getCommandConfig(command), cleaned[1:]...)
	}

	return errors.New("unknown command")
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config, args ...string) error
	cacheKey    string
}

type config struct {
	next     *string
	previous *string
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(config *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for k, v := range commands {
		fmt.Printf("%v: %v\n", k, v.description)
	}

	return nil
}

func commandMap(config *config, args ...string) error {
	return executeMapCommand(config, config.next)
}

func commandMapb(config *config, args ...string) error {
	return executeMapCommand(config, config.previous)
}

func commandExplore(config *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("explore command requires at least 1 argument")
	}

	name := args[0]
	fmt.Printf("Exploring %s...\n", name)
	details, err := pokeapi.GetLocationAreaDetails(name)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range details.PokemonEncounters {
		fmt.Println(" -", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(config *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("catch command requires at least 1 argument")
	}

	name := args[0]
	poke, err := pokeapi.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", poke.Name)
	// Assume 50% catch rate at 100 base exp
	p := 50.0 / float64(poke.BaseExperience)
	success := rand.Float64() < p
	if !success {
		fmt.Printf("%s escaped!\n", poke.Name)
		return nil
	}

	caught[poke.Name] = poke
	fmt.Printf("%s was caught!\n", poke.Name)
	return nil
}

func commandInspect(config *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("inspect command requires at least 1 argument")
	}

	name := args[0]
	poke, ok := caught[name]
	if !ok {
		fmt.Println("You have not caught that Pokemon")
		return nil
	}

	fmt.Println("Name:", poke.Name)
	fmt.Println("Height:", poke.Height)
	fmt.Println("Weight:", poke.Weight)
	fmt.Println("Stats:")
	for _, s := range poke.Stats {
		fmt.Printf("\t-%s: %v\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range poke.Types {
		fmt.Printf("\t- %s\n", t.Type.Name)
	}
	return nil
}

func commandPokedex(config *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for key := range caught {
		fmt.Printf("\t- %s\n", key)
	}
	return nil
}

func getCommandConfig(command cliCommand) *config {
	if command.cacheKey == "" {
		return nil
	}

	cfg, ok := configCache[command.name]
	if !ok {
		cfg = &config{}
		configCache[command.name] = cfg
	}

	return cfg
}

func executeMapCommand(config *config, URL *string) error {
	if config == nil {
		return errors.New("map commands require a non-nil config")
	}

	result, err := pokeapi.GetLocationAreas(URL)
	if err != nil {
		return err
	}

	config.next = result.Next
	config.previous = result.Previous

	for _, area := range result.Results {
		fmt.Println(area.Name)
	}
	return nil
}
