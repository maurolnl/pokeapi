package pokeapi

import (
	"net/http"
	"time"

	"github.com/maurolnl/pokeapi/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
	pokedex    Pokedex
}

func NewClient() Client {
	return Client{
		httpClient: http.Client{},
		cache:      pokecache.NewCache(time.Second * 20),
		pokedex:    NewPokedex(),
	}
}
