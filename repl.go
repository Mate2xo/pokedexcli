package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Mate2xo/pokedexcli/internal/commands"
	"github.com/Mate2xo/pokedexcli/internal/config"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func initRepl(cfg config.Global) {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\nPokedex > ")
		reader.Scan()
		input := cleanInput(reader.Text())
		if len(input) == 0 {
			println("Please enter a command")
			continue
		}

		commandName := input[0]
		args := input[1:]

		command, exists := commands.GetRegister()[commandName]
		if !exists {
			fmt.Printf("Unknown command: '%s'\n", commandName)
			continue
		}

		err := command.Callback(&cfg, args...)
		if err != nil {
			fmt.Printf("/!\\ Error on 'commands.%s' call -> %v\n", cases.Title(language.English).String(input[0]), err)
		}
	}
}

func cleanInput(text string) []string {
	withoutSyms := regexp.MustCompile(`[,!@#$%^&*()]`).ReplaceAllString(text, "")
	inputs := strings.Fields(strings.ToLower(withoutSyms))
	return inputs
}
