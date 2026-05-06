// Package commands groups all launchable commands by the end-user through the REPL
package commands

import (
	"fmt"
	"os"
)

func Exit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
