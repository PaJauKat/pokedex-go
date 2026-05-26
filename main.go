package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/PaJauKat/pokedexgo/internal/pokecache"
)

type config struct {
	Next     string
	Previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

var comandos map[string]cliCommand
var cfg config
var cache *pokecache.Cache
var pokedex map[string]PokemonInfo

func init() {
	pokedex = make(map[string]PokemonInfo)

	comandos = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Printea los comandos disponibles",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "show location areas",
			callback:    commandMap,
		},
		"explore": {
			name: "explore",
			description: "List pokemon en un area",
			callback: commandExplore,	
		},
		"catch": {
			name: "catch",
			description: "Intentar atrapar un pokemon",
			callback: commandCatch,
		},
	}
}

type LocationAreaPage struct {
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonsArea struct {
	Id int `json:"id"`
	Name string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonInfo struct {
	Id int `json:"id"`
	Name string `json:"name"`
	BaseExp int `json:"base_experience"`
}

func commandCatch(cfg *config, args []string) error{
	if len(args) == 0 || len(args) > 1 {
		return fmt.Errorf("se usa: command <pokemonName>\n")
	}

	urlPokemon := "https://pokeapi.co/api/v2/pokemon/" + args[0]

	inicio := time.Now()

	datos, ok := cache.Get(urlPokemon)
	if !ok {
		res, err := http.Get(urlPokemon)
		if err != nil{
			return err
		}

		datos, err = io.ReadAll(res.Body)
		if err != nil{
			return err
		}

		cache.Add(urlPokemon,datos)
	}

	fin := time.Since(inicio)
	fmt.Printf("\n[Tiempo de respuesta: %s]\n", fin)

	var pokemon PokemonInfo
	err := json.Unmarshal(datos,&pokemon)
	if err != nil{
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...", args[0])


	
	if float64(rand.Intn(200)) > math.Min(float64(pokemon.BaseExp), 195.) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		pokedex[pokemon.Name] = pokemon
	}else{
		fmt.Printf("%s escape!\n", pokemon.Name)
	}

	return nil
}

func commandExplore(cfg *config, args []string) error{
	if len(args) == 0 || len(args) > 1 {
		return fmt.Errorf("se usa: command <regionName>\n")
	}

	urlPokemons := "https://pokeapi.co/api/v2/location-area/" + args[0]

	inicio := time.Now()

	datos, ok := cache.Get(urlPokemons)
	if !ok {
		res, err := http.Get(urlPokemons)
		if err != nil{
			return err
		}

		datos, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cache.Add(urlPokemons, datos)
	}

	fin := time.Since(inicio)
	fmt.Printf("\n[Tiempo de respuesta: %s]\n", fin)

	var pokemonsInArea PokemonsArea
	err := json.Unmarshal(datos, &pokemonsInArea)
	if err != nil {
		return err
	}

	fmt.Println("Explorando ",pokemonsInArea.Name)
	for _, v := range pokemonsInArea.PokemonEncounters {
		fmt.Printf(" - %s\n", v.Pokemon.Name)
	}

	return nil
}

func commandMap(cfg *config, _ []string) error {
	var urlAreas string
	if cfg.Next == "" {
		urlAreas = "https://pokeapi.co/api/v2/location-area/"
	} else {
		urlAreas = "https://pokeapi.co/api/v2/location-area/"
	}

	startTime := time.Now()
	
	// check cache
	v, ok := cache.Get(urlAreas)
	var datos []byte
	if !ok {
		res, err := http.Get(urlAreas)
		if err != nil {
			fmt.Println("erro con get")
			return err
		}
		
		datos, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		res.Body.Close()

		//agregar al Cache
		cache.Add(urlAreas, datos)
	}else{
		datos = v
	}

	

	var locationAreas LocationAreaPage
	err := json.Unmarshal(datos, &locationAreas)
	if err != nil {
		fmt.Println("error con el decode")
		return err
	}

	duration := time.Since(startTime)

	fmt.Printf("\n[Tiempo de respuesta: %s]\n", duration)

	for _, v := range locationAreas.Results {
		fmt.Printf(" - %s\n", v.Name)
	}

	cfg.Next = locationAreas.Next
	cfg.Previous = locationAreas.Previous

	return nil

}

func main() {
	fmt.Println("Welcome to the Pokedex!")
	scanner := bufio.NewScanner(os.Stdin)

	cacheRefreshInterval, err := time.ParseDuration("10s")
	if err != nil{
		fmt.Print("Error con el intervalo")
		return
	}
	cache = pokecache.NewCache(cacheRefreshInterval)

	for {
		fmt.Print("KatPoke > ")

		if !scanner.Scan() {
			break
		}

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		v, ok := comandos[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := v.callback(&cfg, input[1:])
		if err != nil {
			fmt.Println("Error con el comando:", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}
}

func commandExit(cfg *config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, _ []string) error {
	fmt.Println("Comandos:")
	for _, v := range comandos {
		fmt.Printf("- %s: %s\n", v.name, v.description)
	}
	return nil
}
