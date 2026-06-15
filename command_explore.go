package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *configStruct, args ...string) error {
	if len(args) != 1 {
		return errors.New("Must provide a location name")
	}
	name := args[0]
	location, err := cfg.pokeapiClient.ListPokemons(name)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", name)
	fmt.Println("Found Pokemon: ")
	for _, item := range location.PokemonEncounters {
		fmt.Println(item.Pokemon.Name)
	}
	return nil
}
