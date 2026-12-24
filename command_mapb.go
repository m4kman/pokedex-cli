package main

import (
	"fmt"
)

func commandMapb(cfg *config, _ *string) error {
	if cfg.previous == nil {
		return fmt.Errorf("you're on the first page")
	}

	areas, err := cfg.pokeapi.GetLocations(cfg.previous)
	if err != nil {
		return err
	}

	cfg.previous = areas.Previous
	cfg.next = areas.Next

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	return nil
}
