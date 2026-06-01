package commands

import "github.com/Mate2xo/pokedexcli/internal/config"

type cliCommand struct {
	Name        string
	description string
	Callback    func(cfg *config.Global, args ...string) error
}

func GetRegister() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			Name:        "exit",
			description: "Exit the Pokedex",
			Callback:    Exit,
		},
		"catch": {
			Name:        "catch <pokemon name>",
			description: "Try to catch a given pokemon",
			Callback:    Catch,
		},
		"explore": {
			Name:        "explore <location area name>",
			description: "List encounterable pokemons in a given location area",
			Callback:    Explore,
		},
		"inspect": {
			Name:        "inspect <pokemon name>",
			description: "Prints stats about a caught pokemon",
			Callback:    Inspect,
		},
		"map": {
			Name:        "map",
			description: "Displays the name of the next 20 location areas in the Pokemon World",
			Callback:    Map,
		},
		"mapb": {
			Name:        "mapb",
			description: "Displays the name of the previous 20 location areas in the Pokemon World",
			Callback:    MapB,
		},
		"pokedex": {
			Name:        "pokedex",
			description: "Shows all caught pokemons",
			Callback:    Pokedex,
		},
		"help": {
			Name:        "help",
			description: "Show available commands and their descriptions",
			Callback:    Help,
		},
	}
}
