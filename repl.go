package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type command struct {
	name        string
	description string
	callback    func() error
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

func startRepl() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		hasInput := scanner.Scan()
		if hasInput {
			input := scanner.Text()
			cleaned := cleanInput(input)
			first := cleaned[0]

			if cmd, ok := commands[first]; ok {
				err := cmd.callback()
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
