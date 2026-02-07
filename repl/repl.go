// Package repl provides the repl processing function
package repl

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var commands map[string]cliCommand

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
	}
}

func Process(text string) error {
	cleaned := cleanInput(text)
	if len(cleaned) == 0 {
		return errors.New("you must type a command")
	}

	cmd := cleaned[0]
	command, ok := commands[cmd]
	if ok {
		return command.callback()
	}

	return errors.New("unknown command")
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for k, v := range commands {
		fmt.Printf("%v: %v\n", k, v.description)
	}

	return nil
}
