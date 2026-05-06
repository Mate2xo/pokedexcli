package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Mate2xo/pokedexcli/commands"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func initRepl() {
	reader := bufio.NewScanner(os.Stdin)
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commands.Exit,
		},
		"help": {
			name:        "help",
			description: "Show available commands and their descriptions",
			callback:    commands.Help,
		},
	}

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()
		input := cleanInput(reader.Text())

		command, exists := commands[input[0]]
		if !exists {
			println("Unknown command")
		} else {
			command.callback()
		}
	}
}

func cleanInput(text string) []string {
	withoutSyms := regexp.MustCompile(`[,!@#$%^&*()]`).ReplaceAllString(text, "")
	inputs := strings.Fields(strings.ToLower(withoutSyms))
	return inputs
}
