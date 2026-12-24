package main

import "fmt"

func explore(cfg *config, area *string) error {
	areaDetails, err := cfg.pokeapi.GetArea(area)
	if err != nil {
		return fmt.Errorf("error fetching area details. err: %w", err)
	}

	fmt.Printf("Exploring Area: %s\n", areaDetails.Name)
	fmt.Println("Pokemons:")
	for _, pokemons := range areaDetails.PokemonEncounters {
		fmt.Println(pokemons.Pokemon.Name)
	}

	return nil
}
