package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/m4kman/pokedex-cli/internal/pokeapi"
)

type config struct {
	commands map[string]command
	next     *string
	previous *string
	pokeapi  pokeapi.Client
	pokedex  map[string]pokeapi.PokemonDetails
}

type command struct {
	name        string
	description string
	callback    func(c *config, s *string) error
}

func getCommands() map[string]command {
	return map[string]command{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    help,
		},
		"map": {
			name:        "map",
			description: "Displays 20 location areas of the Pokemon world",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 location areas of the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a Pokemon world area",
			callback:    explore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a Pokemon and add it to your Pokedex",
			callback:    catch,
		},
		"inspect": {
			name:        "inspect",
			description: "Show the details of a Pokemon you have caught",
			callback:    inspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display your pokedex",
			callback:    pokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    exit,
		},
	}
}

func cleanInput(text string) []string {
	cleaned := strings.Fields(strings.ToLower(text))

	return cleaned
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		hasInput := scanner.Scan()
		if hasInput {
			input := scanner.Text()
			cleaned := cleanInput(input)
			first := cleaned[0]
			var second string

			if cmd, ok := cfg.commands[first]; ok {
				if len(cleaned) > 1 {
					second = cleaned[1]
				}
				err := cmd.callback(cfg, &second)
				if err != nil {
					err = fmt.Errorf("%w", err)
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}

	}
}
