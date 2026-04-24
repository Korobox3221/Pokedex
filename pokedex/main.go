package main

import (
	"github.com/Korobox3221/pokedexcli/internal/pokecache"
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
	"strings"
	"math/rand"
)
type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
    NextURL     *string  // Pointer so we can have nil for "no next page"
    PreviousURL *string
	Cache *pokecache.Cache
	Pokemons map[string]bool
}

func commandHelp(cfg *config, _ string)error{
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

func commandCatch(cfg *config, pokemon string)error{
	var Experience struct{
		Base_exp int `json:"base_experience"`
	}
	url:= fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s",pokemon)
	resp, err := http.Get(url)
	if err != nil{
		fmt.Println(err)
		return err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&Experience)
	if err != nil{
		fmt.Println(err)
		return err
	}
	random:= rand.Float64()
	chance := float64(Experience.Base_exp) / 1000 * 3
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	if random > chance{
		fmt.Printf("%s was caught!\n",pokemon)
		cfg.Pokemons[pokemon] = true
	}else{
		fmt.Printf("%s escaped!\n",pokemon)
	}
	return nil
}
func commandExit(cfg *config, _ string)error{
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
func commandMapb(cfg * config, _ string)error{
		var Location struct{
		Previous string `json:"previous"`
		Next string `json:"next"`
		Results []struct{
			Name string `json:"name"`
		}`json:"results"`

	}
	url:= "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0"
	if cfg.PreviousURL!= nil{
		url = *cfg.PreviousURL
	}
	resp, err:= http.Get(url)
	if err != nil{
		fmt.Println(err)
		return err
	}
	 defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK{
		fmt.Println("Bad status code:", resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(&Location)
	if err != nil{
		fmt.Println(err)
		return err
	}
	for _, area := range(Location.Results){
		fmt.Println(area.Name)
	}
	next := Location.Next
	prev := Location.Previous
	cfg.NextURL = &next
	cfg.PreviousURL = &prev
	return nil



}

func commandExplore(cfg *config, location_name string)error{
	var Pokemons struct{
		Encounters [] struct{
			Pokemon struct{
				Name string `json:"name"`
			}`json:"pokemon"`
		}`json:"pokemon_encounters"`
	}
	url:= fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s",location_name)
	cached_data, Bool:= cfg.Cache.Get(url)
	if !Bool{



	resp, err := http.Get(url)
	if err != nil{
		fmt.Println(err)
		return err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&Pokemons)
	if err != nil{
		fmt.Println(err)
		return err
	}
	fmt.Printf("Exploring %s...\n",location_name)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range(Pokemons.Encounters){
		fmt.Printf(" - %s\n",pokemon.Pokemon.Name)

	}

	databytes , err := json.Marshal(Pokemons)
	if err != nil{
		return err
	}
	cfg.Cache.Add(url, databytes)
	return nil}else{
		err:= json.Unmarshal(cached_data, &Pokemons)
		if err != nil{
		fmt.Println(err)
		return err
	}
	fmt.Printf("Exploring %s...\n",location_name)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range(Pokemons.Encounters){
		fmt.Printf("-%s",pokemon.Pokemon.Name)

	}


	return nil
	}
}

func commandMap(cfg *config, _ string)error{
	var Location struct{
		Previous string `json:"previous"`
		Next string `json:"next"`
		Results []struct{
			Name string `json:"name"`
		}`json:"results"`

	}
	url:= "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0"
	if cfg.NextURL!= nil{
		url = *cfg.NextURL
	}
	cached_data, Bool:= cfg.Cache.Get(url)
	if Bool == false{


	resp, err:= http.Get(url)
	if err != nil{
		fmt.Println(err)
		return err
	}
	 defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK{
		fmt.Println("Bad status code:", resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(&Location)
	if err != nil{
		fmt.Println(err)
		return err
	}
	for _, area := range(Location.Results){
		fmt.Println(area.Name)
	}
	databytes , err := json.Marshal(Location)
	if err != nil{
		return err
	}
	cfg.Cache.Add(url, databytes)
	next := Location.Next
	prev := Location.Previous
	cfg.NextURL = &next
	cfg.PreviousURL = &prev
	return nil
	}else{
		err:= json.Unmarshal(cached_data, &Location)
		if err !=nil{
			return err
		}
		for _,area := range(Location.Results){
			fmt.Println(area.Name)
		}
		next:= Location.Next
		prev := Location.Previous
		cfg.NextURL = &next
		cfg.PreviousURL = &prev
		return nil
	}
}

func commandPokedex(cfg *config, _ string)error{
	var caught_pokes []string
	for p,b := range(cfg.Pokemons){
		if b == true{
			caught_pokes = append(caught_pokes, p)
		}


	}
	fmt.Println("Your Pokedex: ")
	for _, poke := range(caught_pokes){
		fmt.Printf("  - %s\n", poke)
	}
	return nil
}

func commandInspect (cfg *config, pokemon string)error{
		if cfg.Pokemons[pokemon]== false{
			fmt.Println("you have not caught that pokemon")
			return nil
		}

	var Inspect struct{
		Species struct{
			Name string `json:"name"`
		}`json:"species"`
		Height int `json:"height"`
		Weight int `json:"weight"`
		Stats [] struct {
			Base_stat int `json:"base_stat"`
			Stat  struct{
				Name string `json:"name"`
			}`json:"stat"`
		}`json:"stats"`
		Types [] struct{
			Type struct{
				Name string `json:"name"`
			}`json:"type"`
		}`json:"types"`
	}
	url:= fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s",pokemon)
	resp, err := http.Get(url)
	if err != nil{
		fmt.Println(err)
		return err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&Inspect)
	if err !=nil{
		fmt.Println(err)
		return err
	}
	fmt.Printf("Name: %s\n", pokemon)
	fmt.Printf("Height: %v\n", Inspect.Height)
	fmt.Printf("Weight: %v\n", Inspect.Weight)
	fmt.Println("Stats: ")
	for _,stat := range(Inspect.Stats){
		fmt.Printf("  - %s: %v\n",stat.Stat.Name, stat.Base_stat)
	}
	fmt.Println("Types: ")
	for _,t:= range(Inspect.Types){
		fmt.Printf("  - %s\n", t.Type.Name)
	}
	return nil
}
func pokemon_list()(map[string]bool){
	var Pokemon_names struct{
		Results [] struct{
			Name string `json:"name"`
		}`json:"results"`
	}
	url :=  "https://pokeapi.co/api/v2/pokemon"

	resp, err := http.Get(url)
	if err != nil{
		fmt.Println(err)

	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&Pokemon_names)
	if err != nil{
		fmt.Println(err)

	}
	var pokemon_list map[string]bool
	pokemon_list = map[string]bool {}
	for _, pokemon := range(Pokemon_names.Results){
		pokemon_list[pokemon.Name] = false
	}
	return pokemon_list
}


func main() {	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{
        NextURL:     nil,  // Start at the beginning
        PreviousURL: nil,
		Cache: pokecache.NewCache(5 * time.Second),
		Pokemons: pokemon_list(),
    }
	registry:= map[string]cliCommand{
    "exit": {
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    },
	"help":{
		name: "help",
		description: "Programm usage help",
		callback: commandHelp,
	},
	"map":{
		name: "map",
		description: "Show Pokemon map",
		callback: commandMap,
	},
	"mapb":{
		name: "mapb",
		description: "Show Previous Pokemon map",
		callback: commandMapb,
	},
	"explore":{
	name: "explore",
	description: "Show pokemons from the location",
	callback: commandExplore,},
	"catch":{
		name : "catch",
		description: "Catch a pokemon",
		callback: commandCatch,
	},
	"inspect":{
		name: "inspect",
		description: "Inpect caught pokemon",
		callback: commandInspect,
	},
	"pokedex":{
		name: "pokedex",
		description: "Display caught pokemons",
		callback: commandPokedex,
	},
}
	for{
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := strings.ToLower(strings.TrimSpace(scanner.Text()))
		parts:= strings.Fields(input)
		cmd:= parts[0]
		arg := ""

		if len(parts)>1{
			arg = parts[1]
		}
		for i :=range(registry){
			if i == cmd{
				registry[cmd].callback(cfg, arg)
			}
		}
		_, ok := registry[cmd]
		if ok == false{
			fmt.Println("Uknown command")
		}


	}
}
