package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	pokecache "github.com/simonp203/pokedexcli/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*pokedataConfig) error
}

type pokedataConfig struct {
	areaNextUrl     string
	areaPreviousUrl string
	input           []string
	caught          map[string]PokemonDetails
	cache           *pokecache.Cache
}

var commands map[string]cliCommand

func main() {

	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "List next 20 areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List previous 20 areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "List encounters in area. Syntax: explore <area>",
			callback:    commandEncounters,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon. Syntax: catch <pokemon>",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "List information about a pokemon you caught. Syntax: inspect <pokemon>",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List the pokemon you have caught so far",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}

	var config = pokedataConfig{
		areaNextUrl: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		cache:       pokecache.NewCache(time.Second * 5),
		caught:      make(map[string]PokemonDetails),
	}

	s := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex >")

		// Scan for next line of input
		if !s.Scan() {
			break // EOF or error
		}

		input := s.Text()

		cleanedInput := cleanInput(input)

		command, ok := commands[cleanedInput[0]]
		if ok {
			config.input = cleanedInput
			err := command.callback(&config)
			if err != nil {
				fmt.Printf("Error: %s \n", err)
			}
		} else {
			fmt.Print("Unknown command \n")
		}
	}

}

func cleanInput(text string) []string {

	low := strings.ToLower(text)
	result := strings.Fields(low)

	return result
}

func commandExit(*pokedataConfig) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(*pokedataConfig) error {
	fmt.Print("Welcome to the Pokedex! \nUsage: \n\n")
	for _, v := range commands {
		fmt.Printf("%s: %s \n", v.name, v.description)
	}
	return nil
}

func commandMap(config *pokedataConfig) error {
	var val []byte
	var err error

	val, ok := config.cache.Get(config.areaNextUrl)
	if !ok {
		fmt.Print("Fetching data from endpoint \n")
		val, err = getData(config.areaNextUrl)
		if err != nil {
			return err
		}
		config.cache.Add(config.areaNextUrl, val)
	} else {
		fmt.Print("Got data from cache \n")
	}

	js, err := formattedAreas(val)
	if err != nil {
		return err
	}

	for _, v := range js.Results {
		fmt.Print(v.Name + "\n")
	}

	config.areaNextUrl = js.Next
	config.areaPreviousUrl = js.Previous

	return nil
}

func commandMapb(config *pokedataConfig) error {
	if config.areaPreviousUrl == "" {
		fmt.Print("you're on the first page \n")
		return nil
	}

	var val []byte
	var err error

	val, ok := config.cache.Get(config.areaPreviousUrl)
	if !ok {
		fmt.Print("Fetching data from endpoint \n")
		val, err = getData(config.areaPreviousUrl)
		if err != nil {
			return err
		}
		config.cache.Add(config.areaPreviousUrl, val)
	} else {
		fmt.Print("Got data from cache \n")
	}

	js, err := formattedAreas(val)
	if err != nil {
		return err
	}

	for _, v := range js.Results {
		fmt.Print(v.Name + "\n")
	}

	config.areaNextUrl = js.Next
	config.areaPreviousUrl = js.Previous

	return nil
}

func commandEncounters(config *pokedataConfig) error {
	area := config.input[1]

	url := "https://pokeapi.co/api/v2/location-area/" + area

	val, err := getData(url)
	if err != nil {
		return err
	}

	js, err := formattedEncounters(val)
	if err != nil {
		return err
	}

	for _, v := range js.Pokemons {
		fmt.Print(v.Pokemon.Name + "\n")
	}

	return nil

}

func commandCatch(config *pokedataConfig) error {
	target := config.input[1]

	_, ok := config.caught[target]
	if ok {
		fmt.Print("Pokemon already caught!\n")
		return nil
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + target

	val, err := getData(url)
	if err != nil {
		return err
	}

	js, err := formattedPokemonDetails(val)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", js.Name)
	fmt.Printf("Base experience of pokemon is %s\n", strconv.Itoa(js.BaseExperience))

	roll := rand.IntN(200)

	fmt.Printf("Your roll is %s\n", strconv.Itoa(roll))

	if roll > js.BaseExperience {
		fmt.Printf("%s was caught!\n", js.Name)
		config.caught[js.Name] = js
	} else {
		fmt.Printf("%s escaped!\n", js.Name)
	}

	return nil

}

func commandInspect(config *pokedataConfig) error {
	target := config.input[1]

	val, ok := config.caught[target]
	if !ok {
		fmt.Print("you have not caught that pokemon\n")
		return nil
	}

	fmt.Printf("Name: %s\n", val.Name)
	fmt.Printf("Weight: %s\n", strconv.Itoa(val.Weight))
	fmt.Print("Stats:\n")
	for _, stat := range val.Stats {
		fmt.Printf("   -%s: %s\n", stat.Stat.Name, strconv.Itoa(stat.BaseStat))
	}
	fmt.Print("Types:\n")
	for _, t := range val.Types {
		fmt.Printf("   - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(config *pokedataConfig) error {

	if len(config.caught) == 0 {
		fmt.Print("You have not caught any pokemon yet!\n")
	}

	for i := range config.caught {
		fmt.Printf("   - %s\n", i)
	}

	return nil
}
