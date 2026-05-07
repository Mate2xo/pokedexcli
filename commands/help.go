package commands

import "fmt"

func Help() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, command := range GetRegister() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
