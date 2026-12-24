package pokeapi

import (
	"encoding/json"
	"fmt"
)

func unmarshalData[T any](data []byte) (T, error) {
	var locationAreas T

	err := json.Unmarshal(data, &locationAreas)
	if err != nil {
		return locationAreas, fmt.Errorf("error parsing json. err: %w", err)
	}

	return locationAreas, nil
}
