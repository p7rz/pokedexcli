package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *configStruct, args ...string) error {
	if len(args) != 1 {
		return errors.New("Must provide a pokemon name")
	}
	name := args[0]
	data, ok := cfg.Pokedex[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", data.Name)
	fmt.Printf("Height: %v\n", data.Height)
	fmt.Printf("Weight: %v\n", data.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range data.Stats {
		fmt.Printf("	- %s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, t := range data.Types {
		fmt.Printf("	- %v\n", t.Type.Name)
	}
	return nil
}
