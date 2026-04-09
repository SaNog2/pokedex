package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

var (
	exploreURL     = "https://pokeapi.co/api/v2/location-area/"
	pokemonInfoURL = "https://pokeapi.co/api/v2/pokemon/"
	catchThreshold = 50.0
)

type pokeAPIRes struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	}
}

type exploreRes struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonInfo struct {
	ID     int    `json:"id"`
	Exp    int    `json:"base_experience"`
	Name   string `json:"name"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Types  []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

var (
	cache Cache   = *NewCache(5 * time.Second)
	db    Storage = *New()
)

func GetLocations(url string) ([]string, error) {
	res, err := getLocationData(url)
	if err != nil {
		return nil, err
	}
	locations := make([]string, 0)
	for _, location := range res.Results {
		locations = append(locations, location.Name)
	}

	return locations, nil
}

func CatchPokemon(pokemon string) (success bool, err error) {
	url := fmt.Sprintf("%s%s", pokemonInfoURL, pokemon)
	res, err := getPokemonInfo(url)
	if err != nil {
		return false, err
	}
	random := rand.Float64()

	if float64(res.Exp)*random < catchThreshold {
		db.Add(res)
		return true, nil
	}

	return false, nil
}

func ExploreLocation(area string) (pokemons []string, err error) {
	url := fmt.Sprintf("%s%s", exploreURL, area)
	res, err := getExploreData(url)
	if err != nil {
		return nil, err
	}
	pokemons = make([]string, 0)
	for _, pokemon := range res.PokemonEncounters {
		pokemons = append(pokemons, pokemon.Pokemon.Name)
	}
	return pokemons, nil
}

func UpdatePagination(url string) (previous, next *string, err error) {
	res, err := getLocationData(url)
	if err != nil {
		return nil, nil, err
	}
	return res.Previous, res.Next, err
}

func GetPokemonDetails(pokemon string) (caught bool, stats PokemonInfo) {
	caught, stats = db.Get(pokemon)
	return
}

func getLocationData(url string) (pokeAPIRes, error) {
	var data pokeAPIRes
	val, ok := cache.Get(url)

	if !ok {
		var err error
		val, err = makeRequest(url)
		if err != nil {
			return data, err
		}
	}

	err := json.Unmarshal(val, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func GetCaughtPokemons() []string {
	return db.GetAllKeys()
}

func getExploreData(url string) (exploreRes, error) {
	var data exploreRes

	val, ok := cache.Get(url)
	if !ok {
		var err error
		val, err = makeRequest(url)
		if err != nil {
			return data, err
		}
	}

	err := json.Unmarshal(val, &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func getPokemonInfo(url string) (PokemonInfo, error) {
	var pokemon PokemonInfo
	val, ok := cache.Get(url)
	if !ok {
		var err error
		val, err = makeRequest(url)
		if err != nil {
			return pokemon, err
		}
	}

	err := json.Unmarshal(val, &pokemon)
	if err != nil {
		return pokemon, err
	}

	return pokemon, nil
}

func makeRequest(url string) ([]byte, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("could not query api, %v", err)
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error while reading response %v", err)
	}

	cache.Add(url, data)
	return data, nil
}
