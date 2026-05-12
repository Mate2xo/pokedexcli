package commands

import "github.com/Mate2xo/pokedexcli/internal/config"

type cliCommand struct {
	name        string
	description string
	Callback    func(*config.Global) error
}

func GetRegister() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    Exit,
		},
		"map": {
			name:        "map",
			description: "Displays the name of the next 20 location areas in the Pokemon World",
			Callback:    Map,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the name of the previous 20 location areas in the Pokemon World",
			Callback:    MapB,
		},
		"help": {
			name:        "help",
			description: "Show available commands and their descriptions",
			Callback:    Help,
		},
	}
}
