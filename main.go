package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/esardaya/pokedexcli/internal/repl"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			input := scanner.Text()
			if err := repl.Process(input); err != nil {
				fmt.Println("Error:", err)
			}
		}
	}
}
