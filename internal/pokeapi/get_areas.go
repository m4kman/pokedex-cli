package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type PokeLocationAreas struct {
	Count    int                        `json:"count"`
	Next     *string                    `json:"next"`
	Previous *string                    `json:"previous"`
	Results  []PokeLocationAreasResults `json:"results"`
}

type PokeLocationAreasResults struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c *Client) GetAreas(pageURL *string) (PokeLocationAreas, error) {
	url := baseUrl + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)

	var locationAreas PokeLocationAreas

	err = decoder.Decode(&locationAreas)
	if err != nil {
		return PokeLocationAreas{}, fmt.Errorf("error fetching locations. err: %w", err)
	}

	return locationAreas, nil
}
