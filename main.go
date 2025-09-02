package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "github.com/Rehtest/pokedex/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

type Config struct {
	Next     string
	Previous string
	Input    string
	Cache    *pokecache.Cache
	Pokedex  map[string]Pokemon
}

type Location struct {
	Name string
	URL  string
}

type LocationResponse struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type ExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	Name           string        `json:"name"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	BaseExperience int           `json:"base_experience"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Effort   int `json:"effort"`
	Stat     struct {
		Name string `json:"name"` // "hp", "attack", ...
		URL  string `json:"url"`
	} `json:"stat"`
}

type PokemonType struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"type"`
}

type StatBlock struct {
	HP             int
	Attack         int
	Defense        int
	SpecialAttack  int
	SpecialDefense int
	Speed          int
}

func (p Pokemon) StatsFlat() StatBlock {
	var sb StatBlock
	for _, s := range p.Stats {
		switch s.Stat.Name {
		case "hp":
			sb.HP = s.BaseStat
		case "attack":
			sb.Attack = s.BaseStat
		case "defense":
			sb.Defense = s.BaseStat
		case "special-attack":
			sb.SpecialAttack = s.BaseStat
		case "special-defense":
			sb.SpecialDefense = s.BaseStat
		case "speed":
			sb.Speed = s.BaseStat
		}
	}
	return sb
}

func (p Pokemon) TypeNames() []string {
	names := make([]string, 0, len(p.Types))
	for _, t := range p.Types {
		names = append(names, t.Type.Name)
	}
	return names
}

var supportedCommands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex application",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Display help information",
		callback:    commandHelp,
	},
	"map": {
		name:        "locations",
		description: "List all locations",
		callback:    commandLocations,
	},
	"mapb": {
		name:        "locations backward",
		description: "List previous locations",
		callback:    commandLocations,
	},
	"explore": {
		name:        "explore",
		description: "Explore a specific location",
		callback:    exploreLocation,
	},
	"catch": {
		name:        "catch",
		description: "Catch a specific Pokemon",
		callback:    catchPokemon,
	},
	"inspect": {
		name:        "inspect",
		description: "Inspect a caught Pokemon",
		callback:    inspectPokemon,
	},
	"pokedex": {
		name:        "pokedex",
		description: "Show caught Pokemon",
		callback:    pokedexInfo,
	},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cache := pokecache.NewCache(5 * time.Minute)
	config := &Config{Cache: cache}
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		// Guard against empty input
		text := scanner.Text()
		if len(text) == 0 {
			continue
		}

		commandAndArgs := cleanInput(text)
		command := commandAndArgs[0]
		args := commandAndArgs[1:]
		config.Input = command
		if cmd, exists := supportedCommands[command]; exists {
			if err := cmd.callback(config, args); err != nil {
				fmt.Println("Error executing command:", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	splitFunction := func(r rune) bool {
		return r == ' ' || r == ',' || r == ';'
	}

	splitString := strings.FieldsFunc(text, splitFunction)

	var cleanedInput []string
	for _, word := range splitString {
		word = strings.ToLower(strings.TrimSpace(word))
		cleanedInput = append(cleanedInput, word)
	}
	return cleanedInput
}

func commandExit(config *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n\n")

	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: List all locations")
	fmt.Println("mapb: List previous locations")
	fmt.Println("explore <location-area>: Explore a specific location area, e.g. 'explore pastoria-city-area'")
	fmt.Println("catch <pokemon-name>: Catch a specific Pokemon, e.g. 'catch pikachu'")
	fmt.Println("inspect <pokemon-name>: Inspect a caught Pokemon, e.g. 'inspect pikachu'")
	fmt.Println()
	fmt.Println("Note: Location areas and Pokemon names are case-insensitive.")
	return nil
}

func commandLocations(config *Config, args []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	// Handle pagination
	if config.Input == "map" && config.Next != "" {
		url = config.Next
	} else if config.Input == "mapb" {
		if config.Previous != "" {
			url = config.Previous
		} else {
			fmt.Println("you're on the first page")
			return nil
		}
	}

	// ✅ Check cache first
	if cachedData, found := config.Cache.Get(url); found {
		var locationResp LocationResponse
		if err := json.Unmarshal(cachedData, &locationResp); err == nil {
			fmt.Println("Fetched from cache:")
			for _, location := range locationResp.Results {
				fmt.Println(location.Name)
			}
			config.Next = locationResp.Next
			config.Previous = locationResp.Previous
			return nil
		}
	}

	// Fetch from API
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch locations: %v", err)
	}
	defer resp.Body.Close()

	var locationResp LocationResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&locationResp); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	// ✅ Store in cache
	data, err := json.Marshal(locationResp)
	if err == nil {
		config.Cache.Add(url, data)
	}

	// Display locations
	for _, location := range locationResp.Results {
		fmt.Println(location.Name)
	}

	config.Next = locationResp.Next
	config.Previous = locationResp.Previous
	return nil
}

func exploreLocation(config *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location area name, e.g. 'explore pastoria-city-area'")
	}
	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area

	// Check cache first
	if cachedData, found := config.Cache.Get(url); found {
		var exploreResp ExploreResponse
		if err := json.Unmarshal(cachedData, &exploreResp); err == nil {
			printExploreResults(area, exploreResp)
			return nil
		}
	}

	// Fetch from API
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch location area: %v", err)
	}
	defer resp.Body.Close()

	var exploreResp ExploreResponse
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&exploreResp); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	// Store in cache
	data, err := json.Marshal(exploreResp)
	if err == nil {
		config.Cache.Add(url, data)
	}

	printExploreResults(area, exploreResp)
	return nil
}

func printExploreResults(area string, resp ExploreResponse) {
	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")
	for _, encounter := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
}

func catchPokemon(config *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name to catch, e.g. 'catch pikachu'")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	var pokeData Pokemon

	// ✅ Check cache first
	if cachedData, found := config.Cache.Get(url); found {
		if err := json.Unmarshal(cachedData, &pokeData); err != nil {
			return fmt.Errorf("failed to decode cached pokemon: %v", err)
		}
	} else {
		// ✅ Fetch from API
		resp, err := http.Get(url)
		if err != nil || resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to find pokemon %s: %v", pokemonName, err)
		}
		defer resp.Body.Close()

		decoder := json.NewDecoder(resp.Body)
		if err := decoder.Decode(&pokeData); err != nil {
			return fmt.Errorf("failed to decode response: %v", err)
		}

		// ✅ Store in cache
		data, err := json.Marshal(pokeData)
		if err == nil {
			config.Cache.Add(url, data)
		}
	}

	// ✅ Simulate catch chance
	baseSuccessChance := 0.7
	if pokeData.BaseExperience > 100 {
		baseSuccessChance -= 0.2
	} else if pokeData.BaseExperience < 50 {
		baseSuccessChance += 0.1
	}

	if rand.Float64() < baseSuccessChance {
		fmt.Printf("%s was caught!\n", pokeData.Name)
		// Initialize map if nil
		if config.Pokedex == nil {
			config.Pokedex = make(map[string]Pokemon)
		}

		// Add to Pokedex
		config.Pokedex[pokeData.Name] = pokeData

	} else {
		fmt.Printf("%s escaped!\n", pokeData.Name)
	}

	return nil
}

func inspectPokemon(config *Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name to inspect, e.g. 'inspect pikachu'")
	}
	pokemonName := args[0]

	// Check if Pokedex is initialized
	if config.Pokedex == nil {
		return fmt.Errorf("your Pokedex is empty. Catch some Pokemon first")
	}

	pokeData, exists := config.Pokedex[pokemonName]
	if !exists {
		return fmt.Errorf("you haven't caught %s yet. Try catching it first", pokemonName)
	}

	// Flatten stats for easy access
	stats := pokeData.StatsFlat()
	types := pokeData.TypeNames()

	fmt.Printf("Name: %s\n", pokeData.Name)
	fmt.Printf("Height: %d \n", pokeData.Height)
	fmt.Printf("Weight: %d \n", pokeData.Weight)
	fmt.Printf("Stats:\n")
	fmt.Printf("  -hp: %d\n", stats.HP)
	fmt.Printf("  -attack: %d\n", stats.Attack)
	fmt.Printf("  -defense: %d\n", stats.Defense)
	fmt.Printf("  -special-attack: %d\n", stats.SpecialAttack)
	fmt.Printf("  -special-defense: %d\n", stats.SpecialDefense)
	fmt.Printf("  -speed: %d\n", stats.Speed)
	fmt.Printf("Types:\n")
	for _, t := range types {
		fmt.Printf("  - %s\n", t)
	}
	return nil
}

func pokedexInfo(config *Config, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("pokedex command does not take any arguments")
	}

	if config.Pokedex == nil {
		fmt.Println("Your Pokedex is empty. Catch some Pokemon!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range config.Pokedex {
		fmt.Println(" -", name)
	}
	return nil
}
