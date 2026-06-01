package commands

import (
	"bytes"
	"regexp"
	"testing"

	"github.com/Mate2xo/pokedexcli/internal/config"
	"github.com/Mate2xo/pokedexcli/internal/pokeapi"
)

func TestCatchResult(t *testing.T) {
	cases := map[string]struct {
		args     []string
		expected *regexp.Regexp
		stub     map[string]int
	}{
		"prints 'Throwing a Pokeball at <typed name>'": {
			args:     []string{"Pikachu"},
			expected: regexp.MustCompile("Throwing a Pokeball at Pikachu"),
		},
		"prints 'caught' when user had enough luck": {
			args:     []string{"Pikachu"},
			expected: regexp.MustCompile("caught"),
			stub:     map[string]int{"baseXp": 49},
		},
		"prints 'escaped' when user has no luck": {
			args:     []string{"Pikachu"},
			expected: regexp.MustCompile("escaped"),
			stub:     map[string]int{"baseXp": 201},
		},
	}

	for context, c := range cases {
		t.Run(context, func(t *testing.T) {
			buffer := &bytes.Buffer{}
			stub := &pokemonStub{
				Client: pokeapi.Client{},
				BaseXp: c.stub["baseXp"],
			}
			cfg := config.Global{
				PokeapiClient: stub,
				Pokedex:       map[string]pokeapi.Pokemon{},
				Out:           buffer,
			}

			Catch(&cfg, c.args...)

			result := buffer.String()

			if !c.expected.MatchString(result) {
				t.Errorf("expected '%v', got '%v'\n", c.expected, result)
			}
		})
	}
}

func TestCatchAddToPokedex(t *testing.T) {
	t.Run("adds caught pokemons to the user's Pokedex", func(t *testing.T) {
		stub := &pokemonStub{
			Client: pokeapi.Client{},
			BaseXp: 49,
		}
		cfg := config.Global{
			PokeapiClient: stub,
			Out:           &bytes.Buffer{},
			Pokedex:       map[string]pokeapi.Pokemon{},
		}

		Catch(&cfg, "pikachu")
		_, found := cfg.Pokedex["pikachu"]
		if !found {
			t.Error("expected to found pokemon 'pikachu' in Pokedex, found nothing")
		}
	})
}

type pokemonStub struct {
	pokeapi.Client
	BaseXp int
}

func (s pokemonStub) Pokemon(name string) (pokeapi.Pokemon, error) {
	return pokeapi.Pokemon{
		Name:           name,
		BaseExperience: s.BaseXp,
	}, nil
}
