package main

import "github.com/m4kman/pokedex-cli/internal/pokeapi"

func main() {
	client := pokeapi.NewClient()

	config := config{
		commands: getCommands(),
		pokeapi:  client,
		next:     nil,
		previous: nil,
	}

	startRepl(&config)
}
