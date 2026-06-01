package commands

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Catch(cfg *config.Global, args ...string) error {
	if len(args) != 1 {
		return errors.New("please type at most one Pokemon name")
	}

	pokemon, err := cfg.PokeapiClient.Pokemon(args[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(cfg.Out, "Throwing a Pokeball at %s...\n", pokemon.Name)

	if successfulCatch(pokemon.BaseExperience) {
		fmt.Fprintf(cfg.Out, "%s was caught!\n", pokemon.Name)
		cfg.Pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Fprintf(cfg.Out, "%s escaped!\n", pokemon.Name)
	}
	return nil
}

func successfulCatch(xp int) bool {
	var difficulty float64
	given := float64(0)
	easy := float64(xp) / 4
	medium := float64(xp) / 2
	hard := float64(xp) * 0.75
	impossible := float64(xp) + 1
	switch {
	case (xp < 50):
		difficulty = given
	case (xp < 100):
		difficulty = easy
	case (xp < 150):
		difficulty = medium
	case (xp < 200):
		difficulty = hard
	case (xp > 200):
		difficulty = impossible
	}

	var chance int
	if xp == 0 {
		chance = 1
	} else {
		chance = rand.IntN(int(xp))
	}

	return float64(chance) > difficulty
}
