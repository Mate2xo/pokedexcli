package main

import (
	"time"

	"github.com/Mate2xo/pokedexcli/internal/config"
	"github.com/Mate2xo/pokedexcli/internal/pokeapi"
)

func main() {
	cfg := config.Global{
		PokeapiClient: pokeapi.NewClient(5*time.Second, 5*time.Minute),
	}
	initRepl(cfg)
}
