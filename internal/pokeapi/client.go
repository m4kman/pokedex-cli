package pokeapi

import (
	"net/http"
	"time"

	"github.com/m4kman/pokedex-cli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient() Client {
	cache := pokecache.Cache{}
	cache.NewCache(5 * time.Minute)
	return Client{
		httpClient: http.Client{},
		cache:      &cache,
	}
}
