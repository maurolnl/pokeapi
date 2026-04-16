package main

import (
	"fmt"
	"math/rand"
	"os"

	"github.com/maurolnl/pokeapi/internal/pokeapi"
	"github.com/maurolnl/pokeapi/internal/pokemon"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	client   pokeapi.Client
	Next     *string
	Previous *string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show possible commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show next locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show previous locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Show pokemons in location area: provide a {{area}} parameter",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon: provide the pokemon name as a parameter",
			callback:    commandCatchPokemon,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspect a pokemon in the pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Inspect your pokedex",
			callback:    commandPokedex,
		},
	}
}

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")

	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}

func commandMap(cfg *config, args ...string) error {
	locations, err := cfg.client.GetLocations(cfg.Next)
	if err != nil {
		return err
	}

	cfg.Next = locations.Next
	cfg.Previous = locations.Previous

	printLocations(locations)

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	locations, err := cfg.client.GetLocations(cfg.Previous)

	if err != nil {
		return err
	}

	printLocations(locations)

	cfg.Next = locations.Next
	cfg.Previous = locations.Previous

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("You must provide an area to search for pokemons")
	}

	area := args[0]

	pokemons, err := cfg.client.GetPokemonsInLocation(area)

	if err != nil {
		return err
	}

	printPokemons(pokemons)

	return nil
}

func commandCatchPokemon(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("You must provide a pokemon name")
	}

	pokemonName := args[0]

	pokemon, err := cfg.client.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	chance := pokemon.BaseExperience
	if chance > 300 {
		chance = 290
	}

	fmt.Printf("\nThrowing a Pokeball at %s... \n", pokemonName)
	roll := rand.Intn(300) > chance
	if roll {
		fmt.Printf("\n%s catched!!!\n", pokemonName)
		//save pokemon info on db when catch
		cfg.client.AddPokemonToPokedex(pokemonName, pokemon)
		return nil
	}
	fmt.Printf("\nOu, %s slide away...\n", pokemonName)

	return nil
}

func commandInspect(cfg *config, args ...string) error {
	fmt.Printf("%s\n", args)
	fmt.Printf("%d\n", len(args))
	if len(args) < 1 {
		return fmt.Errorf("You must provide a pokemon name")
	}

	pokemon := args[0]

	if pokemon, exists := cfg.client.GetFromPokedex(pokemon); exists {
		printPokemon(pokemon)
		return nil
	}

	fmt.Println("you have not caught that pokemon")

	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	pokedex := cfg.client.GetPokedex()

	printPokedex(pokedex)

	return nil
}

func printPokemon(pokemon pokemon.Pokemon) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Printf("Stats: \n")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types: \n")
	for _, pType := range pokemon.Types {
		fmt.Printf("  -%s\n", pType.Type.Name)
	}
}

func printPokedex(pokedex map[string]pokemon.Pokemon) {
	fmt.Println("Your pokedex:")
	for _, pokemon := range pokedex {
		fmt.Printf("- %s\n", pokemon.Name)
	}
}

func printPokemons(pokemons pokeapi.PokemonsInLocation) {
	for _, pokemonData := range pokemons.PokemonEncounters {
		fmt.Println(pokemonData.Pokemon.Name)
	}
}

func printLocations(locations pokeapi.PokeLocationResponse) {
	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
}
