package main

import (
	"github.com/maurolnl/pokeapi/internal/pokeapi"
)

func main() {
	cfg := &config{
		client: pokeapi.NewClient(),
	}

	startRepl(cfg)
}
