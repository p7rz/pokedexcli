package main

import (
	"fmt"
)

func commandPokedex(cfg *configStruct, args ...string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("No pokemon in the pokedex. Go catch some!")
		return nil
	}
	for _, pokemon := range cfg.Pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
