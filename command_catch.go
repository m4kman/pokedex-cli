package main

import (
	"fmt"
	"math/rand"
)

const catchEase = 50

func catch(cfg *config, name *string) error {
	if *name == "" {
		return fmt.Errorf("catch needs a pokemon. usage: catch pikachu")
	}

	pokemon, err := cfg.pokeapi.GetPokemon(name)
	if err != nil {
		return fmt.Errorf("error fetching pokemon. err: %w", err)
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if !isCaught(pokemon.BaseExperience) {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	cfg.pokedex[pokemon.Name] = pokemon
	fmt.Printf("%s was caught!\n", pokemon.Name)

	return nil
}

func isCaught(baseExperience int) bool {
	return rand.Intn(baseExperience+catchEase) < catchEase
}
