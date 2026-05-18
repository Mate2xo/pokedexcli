package commands

import (
	"fmt"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Help(*config.Global, ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, command := range GetRegister() {
		fmt.Printf("%s: %s\n", command.Name, command.description)
	}
	return nil
}
