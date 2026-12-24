package main

import (
	"fmt"
)

func commandMapf(cfg *config) error {
	locationAreas, err := cfg.pokeapi.GetAreas(cfg.next)
	if err != nil {
		return err
	}

	cfg.next = locationAreas.Next
	cfg.previous = locationAreas.Previous

	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}

	return nil
}
