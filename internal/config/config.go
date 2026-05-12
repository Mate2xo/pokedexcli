// Package config tracks global app state and user interations.
package config

import "github.com/Mate2xo/pokedexcli/internal/pokeapi"

type LocationAreaUrls struct {
	Next     *string
	Previous *string
}

type Global struct {
	LocationAreaUrls LocationAreaUrls
	PokeapiClient    pokeapi.Client
}
