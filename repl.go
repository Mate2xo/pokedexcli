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

		command, exists := commands.GetRegister()[input[0]]
		if !exists {
			fmt.Printf("Unknown command: '%s'\n", input[0])
			continue
		}

		err := command.Callback(&cfg)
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
