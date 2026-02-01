package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"

	"github.com/jan-bootdev/pokedex/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

type config struct {
	next    string
	prev    string
	cache   *internal.Cache
	arg     []string
	catched map[string]Pokemon
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(cfg *config) error {
	requestUrl := cfg.next

	if requestUrl == "" {
		requestUrl = mapUrl
	}

	resp, err := CachedRequest[MapResponse](requestUrl, cfg.cache)
	if err != nil {
		return err
	}

	for _, location := range resp.Entries {
		fmt.Println(location.Name)
	}

	cfg.next = resp.Next
	cfg.prev = resp.Prev

	return nil
}

func commandMapb(cfg *config) error {
	requestUrl := cfg.prev

	if requestUrl == "" {
		requestUrl = mapUrl
	}

	resp, err := CachedRequest[MapResponse](requestUrl, cfg.cache)
	if err != nil {
		return err
	}

	for _, location := range resp.Entries {
		fmt.Println(location.Name)
	}

	cfg.next = resp.Next
	cfg.prev = resp.Prev

	return nil
}

func commandExplore(cfg *config) error {

	requestUrl := fmt.Sprintf("%s/%s", mapUrl, cfg.arg[0])

	resp, err := CachedRequest[LocationAreaResponse](requestUrl, cfg.cache)
	if err != nil {
		return err
	}

	fmt.Println(fmt.Sprintf("Exploring %s ... ", cfg.arg[0]))

	for _, encounter := range resp.PokemonEncounters {
		fmt.Println("- " + encounter.Pokemon.Name)
	}

	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex")
	return nil
}

func commandCatch(cfg *config) error {
	requestUrl := fmt.Sprintf("%s/%s", pokemonUrl, cfg.arg[0])

	resp, err := CachedRequest[Pokemon](requestUrl, cfg.cache)
	if err != nil {
		return err
	}

	if resp.Name == "" {
		return errors.New("Pokemon not found")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", resp.Name)

	if rand.Float32() < 0.5 {
		cfg.catched[resp.Name] = resp
		fmt.Printf("%s was caught!\n", resp.Name)
	} else {
		fmt.Printf("%s escaped!\n", resp.Name)
	}

	return nil
}

func commandInspect(cfg *config) error {
	pokemon, ok := cfg.catched[cfg.arg[0]]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n ", pokemon.Height)
	fmt.Printf("Weight: %d\n ", pokemon.Weight)
	fmt.Printf("Stats:\n")
	for _, v := range pokemon.Stats {
		fmt.Printf("\t-%s: %v\n", v.Stat.Name, v.BaseStat)
	}

	fmt.Printf("Types:\n")
	for _, v := range pokemon.Types {
		fmt.Printf("\t-%s\n", v.Type.Name)
	}

	return nil
}

func commandList(cfg *config) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.catched {
		fmt.Printf("-%s\n", pokemon.Name)
	}

	return nil
}

func main() {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show this help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show the map of the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the map of the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore an area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all your pokemon",
			callback:    commandList,
		},
	}

	userInput := ""
	cfg := &config{"", "", internal.NewCache(5000), []string{}, make(map[string]Pokemon)}
	scanner := bufio.NewScanner(os.Stdin)
Scan:
	for {
		fmt.Print("Pokedex > ")
		switch scanner.Scan() {
		case true:
			userInput = scanner.Text()
			cleaned := cleanInput(userInput)

			if command, ok := commands[cleaned[0]]; ok {
				cfg.arg = cleaned[1:]
				err := command.callback(cfg)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}

			userInput = ""
		case false:
			break Scan
		}
	}
}
