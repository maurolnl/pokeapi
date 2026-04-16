package pokeapi

import (
	"github.com/maurolnl/pokeapi/internal/pokemon"
)

type Pokedex struct {
	pokedex map[string]pokemon.Pokemon
}

func NewPokedex() Pokedex {
	return Pokedex{
		pokedex: map[string]pokemon.Pokemon{},
	}
}
func (c *Client) AddPokemonToPokedex(pokename string, pokemon pokemon.Pokemon) {
	if _, exists := c.pokedex.pokedex[pokename]; exists {
		return
	}

	c.pokedex.pokedex[pokename] = pokemon
}

func (c *Client) DeletePokemonFromPokedex(pokename string) {
	delete(c.pokedex.pokedex, pokename)
}

func (c *Client) GetFromPokedex(pokename string) (pokemon.Pokemon, bool) {
	pokemon, exists := c.pokedex.pokedex[pokename]

	return pokemon, exists
}

func (c *Client) GetPokedex() map[string]pokemon.Pokemon {
	return c.pokedex.pokedex
}
