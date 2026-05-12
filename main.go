package main

import (
	"github.com/Mate2xo/pokedexcli/internal/config"
	"github.com/Mate2xo/pokedexcli/internal/pokeapi"
)

func main() {
	cfg := config.Global{
		PokeapiClient: pokeapi.NewClient(),
	}
	initRepl(cfg)
}
