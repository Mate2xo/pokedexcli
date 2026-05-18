package commands

import (
	"errors"
	"fmt"

	"github.com/Mate2xo/pokedexcli/internal/config"
	"github.com/Mate2xo/pokedexcli/internal/pokeapi"
)

func Map(cfg *config.Global, args ...string) error {
	response, err := cfg.PokeapiClient.LocationAreas(cfg.LocationAreaUrls.Next)
	if err != nil {
		return err
	}

	updatePagesURLsAndPrintResults(cfg, response)
	return nil
}

func MapB(cfg *config.Global, args ...string) error {
	previousAddr := cfg.LocationAreaUrls.Previous
	if previousAddr == nil {
		return errors.New("you're on the first page")
	}

	response, err := cfg.PokeapiClient.LocationAreas(previousAddr)
	if err != nil {
		return err
	}

	updatePagesURLsAndPrintResults(cfg, response)
	return nil
}

// private

func updatePagesURLsAndPrintResults(cfg *config.Global, response pokeapi.LocationAreasResponse) {
	cfg.LocationAreaUrls.Previous = response.Previous
	cfg.LocationAreaUrls.Next = response.Next

	for _, area := range response.Results {
		fmt.Println(area.Name)
	}
}
