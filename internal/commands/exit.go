// Package commands groups all launchable commands by the end-user through the REPL
package commands

import (
	"fmt"
	"os"

	"github.com/Mate2xo/pokedexcli/internal/config"
)

func Exit(*config.Global, ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
