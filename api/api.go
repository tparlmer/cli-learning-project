package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tparlmer/pokedexcli/internal/pokecache"
	"github.com/tparlmer/pokedexcli/internal/pokedex"
)

// See below URL for full pokeapi documentation
// https://pokeapi.co/docs

// Client is
type Client struct {
	http    *http.Client
	cache   *pokecache.Cache
	Pokedex *pokedex.Pokedex
}

type PokemonLocationArea struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Pokemon list is the list of pokemon for a specific location ID in pokeAPI
// Commenting out fields from API response that we don't need
type PokemonList struct {
	ID       int `json:"id"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func NewClient(interval time.Duration) *Client {
	return &Client{
		http:    &http.Client{Timeout: 10 * time.Second},
		cache:   pokecache.NewCache(interval), // construct pokecache
		Pokedex: pokedex.NewPokedex(),
	}
}

const baseLocationURL = "https://pokeapi.co/api/v2/location-area"
const basePokemonURL = "https://pokeapi.co/api/v2/pokemon"

func (c *Client) GetPokemonFromSpecificLocation(name string) (PokemonList, error) {
	// example endpoint: "https://pokeapi.co/api/v2/location-area/{name}/

	// determine if this location has been called already
	// Pagination URL is unique string key for cache values
	// For this call the 'nameURL' is the unique cache value
	// if so retrieve pokemon list from cache
	var fullURL string
	// if nameURL == nil {
	// 	// we want this to be "https://pokeapi.co/api/v2/location-area/{name}/
	fullURL = baseLocationURL + "/" + name + "/"
	// } else {
	// 	fullURL = *nameURL
	// }

	// make API call to full url
	body, ok := c.cache.Get(fullURL)
	if !ok {
		// network call here if no cache value found
		res, err := http.Get(fullURL)
		if err != nil {
			return PokemonList{}, fmt.Errorf("Error making get request: %w", err)
		}
		defer res.Body.Close()

		// Reads Body from HTTP response to a byte string
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return PokemonList{}, fmt.Errorf("Unkown error: %w", err)
		}
		if res.StatusCode > 299 {
			return PokemonList{}, fmt.Errorf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
		}

		// at this point body should be a slice of bytes
		//fmt.Printf("%s", body)

		// Add API call body to the cache
		c.cache.Add(fullURL, body)
	}
	// cache the result

	// Declare struct and unmarshal byte data into struct
	list := PokemonList{}
	err := json.Unmarshal(body, &list)
	if err != nil {
		return PokemonList{}, fmt.Errorf("Error occurred with Unmarshal process: %w", err)
	}
	// Return list of pokemon from a specific location
	return list, nil
}

func (c *Client) GetPokemonLocations(pageURL *string) (PokemonLocationArea, error) {

	// Check if pagination URL is empty (nil)
	var fullURL string
	if pageURL == nil {
		fullURL = baseLocationURL
	} else {
		// need to dereference pointer
		fullURL = *pageURL
	}

	// if present, skip the network call and unmarshal the []byte from the cache
	body, ok := c.cache.Get(fullURL)
	if !ok {
		// network call should happen on the !ok condition
		// Make API call (should happen if cache response is !ok)
		res, err := http.Get(fullURL)
		if err != nil {
			return PokemonLocationArea{}, fmt.Errorf("getting locations: %w", err)
		}
		defer res.Body.Close()

		// Reads Body from HTTP response to a byte string
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return PokemonLocationArea{}, fmt.Errorf("Unkown error: %w", err)
		}
		if res.StatusCode > 299 {
			return PokemonLocationArea{}, fmt.Errorf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
		}

		// at this point body should be a slice of bytes
		//fmt.Printf("%s", body)

		// Add API call body to the cache
		c.cache.Add(fullURL, body)
	}

	// Declare struct and unmarshal byte data into struct
	locations := PokemonLocationArea{}
	err := json.Unmarshal(body, &locations)
	if err != nil {
		return PokemonLocationArea{}, fmt.Errorf("Error occurred with Unmarshal process: %w", err)
	}
	return locations, nil
}

func (c *Client) GetPokemon(pokemonName string) (pokedex.Pokemon, error) {
	// check the cache/pokedex
	// pokemon URL
	fullURL := basePokemonURL + "/" + pokemonName + "/"
	// can catch duplicates of pokemon??
	// IF not in cache Make API call
	res, err := http.Get(fullURL)
	if err != nil {
		return pokedex.Pokemon{}, fmt.Errorf("Error getting pokemon from pokeapi", err)
	}
	defer res.Body.Close()

	// Read bytestring body from response
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return pokedex.Pokemon{}, fmt.Errorf("Unkown error: %w", err)
	}
	if res.StatusCode > 299 {
		return pokedex.Pokemon{}, fmt.Errorf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	}

	// Unmarshal json
	pokemon := pokedex.Pokemon{}
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return pokedex.Pokemon{}, fmt.Errorf("Error occurred with Unmarshal process: %w", err)
	}

	// add pokemon to pokedex
	c.Pokedex.Add(pokemonName, pokemon)

	return pokemon, nil
}
