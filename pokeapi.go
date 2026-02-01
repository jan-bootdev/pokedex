package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jan-bootdev/pokedex/internal"
)

const baseUrl string = "https://pokeapi.co/api/v2"
const mapUrl string = baseUrl + "/location-area"
const pokemonUrl string = baseUrl + "/pokemon"

type MapResponse struct {
	Count   int        `json:"count"`
	Next    string     `json:"next"`
	Prev    string     `json:"prev"`
	Entries []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonEncounter struct {
	Pokemon PokemonEncounterPokemon `json:"pokemon"`
}

type PokemonEncounterPokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Pokemon struct {
	Id     int            `json:"id"`
	Name   string         `json:"name"`
	Height int            `json:"height"`
	Weight int            `json:"weight"`
	Stats  []PokemonStats `json:"stats"`
	Types  []PokemonTyp   `json:"types"`
}

type PokemonTyp struct {
	Slot int            `json:"slot"`
	Type PokemonTypType `json:"type"`
}

type PokemonTypType struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonStats struct {
	BaseStat int             `json:"base_stat"`
	Effort   int             `json:"effort"`
	Stat     PokemonStatType `json:"stat"`
}

type PokemonStatType struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationAreaResponse struct {
	Id                   int                       `json:"id"`
	Name                 string                    `json:"name"`
	GameIndex            int                       `json:"game_index"`
	EncounterMethodRates []EncounterMethodRateType `json:"encounter_method_rates"`
	PokemonEncounters    []PokemonEncounter        `json:"pokemon_encounters"`
}

type EncounterMethodRateType struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func CachedRequest[T any](url string, c *internal.Cache) (T, error) {
	var zero T
	data, ok := c.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return zero, err
		}

		defer res.Body.Close()

		if res.StatusCode != 200 {
			return zero, fmt.Errorf("api returned: %v", res.StatusCode)
		}

		var parsed T
		if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
			return zero, err
		}
		return parsed, nil
	}

	var parsed T

	if err := json.Unmarshal(data, &parsed); err != nil {
		return zero, err
	}
	return parsed, nil
}

func Request[T any](url string) (T, error) {
	var zero T
	res, err := http.Get(url)
	if err != nil {
		return zero, err
	}

	defer res.Body.Close()

	if res.StatusCode != 200 {
		return zero, fmt.Errorf("api returned: %v", res.StatusCode)
	}

	var parsed T
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return zero, err
	}
	return parsed, nil
}
