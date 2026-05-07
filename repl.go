package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Mate2xo/pokedexcli/commands"
)

func initRepl() {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()
		input := cleanInput(reader.Text())

		command, exists := commands.GetRegister()[input[0]]
		if !exists {
			println("Unknown command")
		} else {
			command.Callback()
		}
	}
}

func cleanInput(text string) []string {
	withoutSyms := regexp.MustCompile(`[,!@#$%^&*()]`).ReplaceAllString(text, "")
	inputs := strings.Fields(strings.ToLower(withoutSyms))
	return inputs
}
