package commands

import (
	"errors"
	"fmt"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Inspect(cfg *config.Global, args ...string) error {
	if len(args) != 1 {
		return errors.New("please type at most one Pokemon name")
	}

	name := args[0]
	pokemon, found := cfg.Pokedex[name]
	if !found {
		return errors.New("you have not caught this pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
