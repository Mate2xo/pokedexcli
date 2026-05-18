package commands

import (
	"errors"
	"fmt"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Explore(cfg *config.Global, args ...string) error {
	if len(args) != 1 {
		return errors.New("please type a location area name or id to explore")
	}

	name := args[0]
	area, err := cfg.PokeapiClient.LocationArea(name)
	if err != nil {
		return err
	}

	println("Found Pokemon:")
	for _, encounter := range area.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
