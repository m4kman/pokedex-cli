package main

import (
	"fmt"
)

func help(cfg *config, _ *string) error {
	commands := cfg.commands
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")

	for _, v := range commands {
		fmt.Printf("%s: %s\n", v.name, v.description)
	}

	return nil
}
