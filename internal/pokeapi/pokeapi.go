package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/maurolnl/pokeapi/internal/pokemon"
)

var baseURL = "https://pokeapi.co/api/v2/"
var locationBaseUrl = "https://pokeapi.co/api/v2/location-area"

func (c *Client) GetLocations(next *string) (PokeLocationResponse, error) {
	url := locationBaseUrl
	var locations PokeLocationResponse

	if next != nil { //only first call is null
		url = *next
	}

	//Attempt to get data from cache
	if entry, exists := c.cache.Get(url); exists {
		fmt.Println("\n Reading from cache")
		json.Unmarshal(entry, &locations)
		return locations, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return PokeLocationResponse{}, fmt.Errorf("Error retrieving poke locations: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokeLocationResponse{}, fmt.Errorf("Error reading response: %w", err)
	}

	c.cache.Add(url, data) //Add entry to the cache for next req
	json.Unmarshal(data, &locations)

	return locations, nil
}

func (c *Client) GetPokemon(pokemonName string) (pokemon.Pokemon, error) {
	if pokemonName == "" {
		return pokemon.Pokemon{}, fmt.Errorf("Empty pokemon name")
	}
	url := baseURL + "pokemon/" + pokemonName
	var p pokemon.Pokemon

	//Attempt to get data from cache
	if pokemonData, exists := c.cache.Get(url); exists {
		fmt.Println("\n Reading from cache")
		json.Unmarshal(pokemonData, &p)
		return p, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return pokemon.Pokemon{}, fmt.Errorf("Error getting pokemon data: %w", err)
	}
	if res.StatusCode == 404 {
		return pokemon.Pokemon{}, fmt.Errorf("Pokemon not found!")
	}

	pokemonData, err := io.ReadAll(res.Body)
	if err != nil {
		return pokemon.Pokemon{}, fmt.Errorf("Error reading pokemon data: %w", err)
	}

	c.cache.Add(url, pokemonData)
	json.Unmarshal(pokemonData, &p)

	return p, nil
}

func (c *Client) GetPokemonsInLocation(area string) (PokemonsInLocation, error) {
	url := locationBaseUrl + "/" + area
	var pokemons PokemonsInLocation

	//Attempt to get data from cache
	if entry, exists := c.cache.Get(url); exists {
		fmt.Println("\n Reading from cache")
		json.Unmarshal(entry, &pokemons)
		return pokemons, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return PokemonsInLocation{}, fmt.Errorf("Error getting pokemons in location: %w", err)
	}

	pokeData, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonsInLocation{}, fmt.Errorf("Error reading pokemons in location: %w", err)
	}

	c.cache.Add(url, pokeData)
	json.Unmarshal(pokeData, &pokemons)

	return pokemons, nil
}
