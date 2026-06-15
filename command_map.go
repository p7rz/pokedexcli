package main

import (
	"errors"
	"fmt"
)

func commandMap(cfg *configStruct, args ...string) error {
	locationsResp, err := cfg.pokeapiClient.ListAreas(cfg.Next)
	if err != nil {
		return err
	}
	cfg.Next = locationsResp.Next
	cfg.Previous = locationsResp.Previous

	for _, item := range locationsResp.Results {
		fmt.Println(item.Name)
	}
	return nil
}

func commandMapb(cfg *configStruct, args ...string) error {
	if cfg.Previous == nil {
		return errors.New("you're on the first page")
	}
	locationResp, err := cfg.pokeapiClient.ListAreas(cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = locationResp.Next
	cfg.Previous = locationResp.Previous

	for _, item := range locationResp.Results {
		fmt.Println(item.Name)
	}
	return nil
}
