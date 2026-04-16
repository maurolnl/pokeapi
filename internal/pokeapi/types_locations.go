package pokeapi

type PokeLocationResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokeLocationResponse struct {
	Count    int                  `json:"count"`
	Next     *string              `json:"next"`
	Previous *string              `json:"previous"`
	Results  []PokeLocationResult `json:"results"`
}

type PokemonsInLocation struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}
