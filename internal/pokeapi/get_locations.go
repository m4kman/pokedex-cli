package pokeapi

import (
	"fmt"
	"io"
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

func (c *Client) GetLocations(pageURL *string) (PokeLocationAreas, error) {
	url := baseUrl + "/location-area?offset=0&limit=20"
	if pageURL != nil {
		url = *pageURL
	}

	if cacheHit, ok := c.cache.Get(url); ok {
		fmt.Println("cache hit")
		return unmarshalData[PokeLocationAreas](cacheHit)
	}

	fmt.Println("cache miss")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	if res.StatusCode > 299 {
		return PokeLocationAreas{}, fmt.Errorf("request failed. code: %v", res.StatusCode)
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	areas, err := unmarshalData[PokeLocationAreas](data)
	if err != nil {
		return PokeLocationAreas{}, err
	}

	c.cache.Add(url, data)

	return areas, nil
}
