package main

import "fmt"

func explore(cfg *config, area *string) error {
	if *area == "" {
		return fmt.Errorf("explore requires an area. usage: explore canalave-city-area")
	}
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
