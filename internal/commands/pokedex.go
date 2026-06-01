package commands

import (
	"fmt"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Pokedex(cfg *config.Global, args ...string) error {
	if len(cfg.Pokedex) == 0 {
		println("You caught no pokemons yet")
		return nil
	}

	for pokemon := range cfg.Pokedex {
		println("Your Pokedex:")
		fmt.Printf(" - %s\n", pokemon)
	}
	return nil
}
