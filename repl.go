package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commands map[string]command
}

type command struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]command {
	return map[string]command{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    exit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    help,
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

			if cmd, ok := cfg.commands[first]; ok {
				err := cmd.callback(cfg)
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
