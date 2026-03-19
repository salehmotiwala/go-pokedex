package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("You must provide a pokemon name.")
	}

	pokemonName := args[0]

	if _, isCaught := cfg.pokedex[pokemonName]; isCaught {
		fmt.Println(pokemonName + " is already caught!")
		return nil
	}

	fmt.Println("Throwing a Pokeball at " + pokemonName + "...")

	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)

	if err != nil {
		return err
	}

	chance := rand.Intn(pokemon.BaseExperience)

	if chance < (pokemon.BaseExperience / 2) {
		fmt.Println(pokemonName + " escaped!")
		return nil
	}

	cfg.pokedex[pokemonName] = pokemon

	fmt.Println(pokemonName + " was caught!")

	return nil
}
