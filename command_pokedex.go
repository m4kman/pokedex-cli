package main

import "fmt"

func pokedex(cfg *config, _ *string) error {
	fmt.Println("Your Pokedex:")
	for k := range cfg.pokedex {
		fmt.Printf("- %s\n", k)
	}

	return nil
}
