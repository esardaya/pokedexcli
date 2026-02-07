// Package repl provides the repl processing function
package repl

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/esardaya/pokedexcli/internal/pokeapi"
)

var (
	commands    map[string]cliCommand
	configCache map[string]*config // Accessing a map's value (configCache[key]) returns a COPY of the value (if it's not a ponter)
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
	}
	configCache = make(map[string]*config)
}

func Process(text string) error {
	cleaned := cleanInput(text)
	if len(cleaned) == 0 {
		return errors.New("you must type a command")
	}

	cmd := cleaned[0]
	command, ok := commands[cmd]
	if ok {
		return command.callback(getCommandConfig(command))
	}

	return errors.New("unknown command")
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config) error
	cacheKey    string
}

type config struct {
	next     *string
	previous *string
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(config *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for k, v := range commands {
		fmt.Printf("%v: %v\n", k, v.description)
	}

	return nil
}

func commandMap(config *config) error {
	return executeMapCommand(config, config.next)
}

func commandMapb(config *config) error {
	return executeMapCommand(config, config.previous)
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
