package main

import "github.com/m4kman/pokedex-cli/internal/pokeapi"

func main() {
	client := pokeapi.NewClient()

	config := config{
		commands: getCommands(),
		pokeapi:  client,
		pokedex:  make(map[string]pokeapi.PokemonDetails),
		next:     nil,
		previous: nil,
	}

	startRepl(&config)
}
