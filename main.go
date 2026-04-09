package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/SaNog2/pokedexcli/internal"
)

var (
	apiURL        = "https://pokeapi.co/api/v2/location-area/"
	supportedCmds map[string]cliCommand
	baseConfig    = Config{
		nextURL: &apiURL,
	}
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *Config, args ...string) error
}

type Config struct {
	nextURL     *string
	previousURL *string
}

func initSupportedCmds() {
	supportedCmds = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Shows the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Shows the previous 20 locations",
			callback:    commanMapBack,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Explore an area and see what pokemon you can catch",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Used to inspect an already caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all the caught pokemons",
			callback:    commandPokedex,
		},
	}
}

func main() {
	initSupportedCmds()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()

		cmds := cleanInput(input)

		if len(cmds) <= 0 {
			continue
		}

		cmd, ok := supportedCmds[cmds[0]]
		if !ok {
			fmt.Println("Unkown command")
			continue
		}

		err := cmd.callback(&baseConfig, cmds[1:]...)
		if err != nil {
			continue
		}
	}
}

func commandExit(cfg *Config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, args ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range supportedCmds {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *Config, args ...string) error {
	if cfg.nextURL == nil {
		fmt.Println("You have seen all location go back (mapb)")
		return nil
	}
	locations, err := internal.GetLocations(*cfg.nextURL)
	if err != nil {
		return err
	}

	for _, loc := range locations {
		fmt.Println(loc)
	}

	cfg.previousURL, cfg.nextURL, err = internal.UpdatePagination(*cfg.nextURL)
	if err != nil {
		return err
	}

	return nil
}

func commanMapBack(cfg *Config, args ...string) error {
	if cfg.previousURL == nil {
		fmt.Println("You cannot go back use map to explore")
		return nil
	}
	locations, err := internal.GetLocations(*cfg.previousURL)
	if err != nil {
		return err
	}

	for _, loc := range locations {
		fmt.Println(loc)
	}

	cfg.previousURL, cfg.nextURL, err = internal.UpdatePagination(*cfg.previousURL)
	if err != nil {
		return err
	}

	return nil
}

func commandExplore(cfg *Config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("Usage explore <area>")
		return nil
	}
	pokemons, err := internal.ExploreLocation(args[0])
	if err != nil {
		fmt.Printf("could not fetch pokemons for area %s, %v\n", args[0], err)
		return nil
	}

	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemons {
		fmt.Printf(" - %s\n", pokemon)
	}
	return nil
}

func commandCatch(cfg *Config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("Usage catch <pokemon name>")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	caught, err := internal.CatchPokemon(args[0])
	if err != nil {
		fmt.Println("Error while catching pokemon")
		return nil
	}

	if caught {
		fmt.Printf("%s was caught\n", args[0])
	} else {
		fmt.Printf("%s escaped\n", args[0])
	}
	return nil
}

func commandInspect(cfg *Config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("Usage inspect <pokemon_name>")
		return nil
	}

	caught, stats := internal.GetPokemonDetails(args[0])

	if !caught {
		fmt.Println("you have not caught that pokemon yet")
		return nil
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", stats.Name, stats.Height, stats.Weight)
	fmt.Println("Types:")
	for _, pktype := range stats.Types {
		fmt.Println(" - ", pktype.Type.Name)
	}
	return nil
}

func commandPokedex(cfg *Config, args ...string) error {
	pokemons := internal.GetCaughtPokemons()
	if len(pokemons) <= 0 {
		fmt.Println("You have not caught any pokemon yet...")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, pkm := range pokemons {
		fmt.Println(" - ", pkm)
	}
	return nil
}
