package commands

type cliCommand struct {
	name        string
	description string
	Callback    func() error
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
			description: "Displays the name of 20 location areas in the Pokemon World",
			Callback:    Map,
		},
		"help": {
			name:        "help",
			description: "Show available commands and their descriptions",
			Callback:    Help,
		},
	}
}
