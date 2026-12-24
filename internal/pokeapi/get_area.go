package pokeapi

import (
	"fmt"
	"io"
	"net/http"
)

type PokeAreaDetails struct {
	ID                int                `json:"id"`
	Name              string             `json:"name"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c *Client) GetArea(area *string) (PokeAreaDetails, error) {
	url := baseUrl + "/location-area/" + *area
	if cacheHit, ok := c.cache.Get(url); ok {
		fmt.Println("cache hit")
		return unmarshalData[PokeAreaDetails](cacheHit)
	}

	fmt.Println("cache miss")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokeAreaDetails{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokeAreaDetails{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokeAreaDetails{}, err
	}

	areaDetails, err := unmarshalData[PokeAreaDetails](data)
	if err != nil {
		return PokeAreaDetails{}, err
	}

	c.cache.Add(url, data)

	return areaDetails, nil
}
