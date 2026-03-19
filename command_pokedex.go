package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("You have not caught any Pokemons.")
		return nil
	}

	fmt.Println("Your pokedex:")
	for key := range cfg.pokedex {
		fmt.Printf("	- %s\n", key)
	}

	return nil
}
