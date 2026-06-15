package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *configStruct, args ...string) error {
	if len(args) != 1 {
		return errors.New("Must provide a pokemon name")
	}
	name := args[0]
	pokemonData, err := cfg.pokeapiClient.PokemonData(name)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	caught := catchCheck(pokemonData.BaseExperience)
	if caught {
		cfg.Pokedex[name] = pokemonData
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}

func catchCheck(xp int) bool {
	randomness := rand.Intn(xp)
	catchChance := 20 + randomness
	if catchChance > xp {
		return true
	} else {
		return false
	}
}
