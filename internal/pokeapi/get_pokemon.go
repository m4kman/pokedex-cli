package pokeapi

import (
	"fmt"
	"io"
	"net/http"
)

type PokemonDetails struct {
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

func (c *Client) GetPokemon(name *string) (PokemonDetails, error) {
	url := baseUrl + "/pokemon/" + *name
	if cacheHit, ok := c.cache.Get(url); ok {
		return unmarshalData[PokemonDetails](cacheHit)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonDetails{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonDetails{}, err
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return PokemonDetails{}, fmt.Errorf("no pokemon called %q", *name)
	}

	if res.StatusCode > 299 {
		return PokemonDetails{}, fmt.Errorf("request failed. code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonDetails{}, err
	}

	pokemon, err := unmarshalData[PokemonDetails](data)
	if err != nil {
		return PokemonDetails{}, err
	}

	c.cache.Add(url, data)

	return pokemon, nil
}
