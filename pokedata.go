package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationAreaResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Encounters struct {
	Pokemons []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonDetails struct {
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int  `json:"base_stat"`
	Effort   int  `json:"effort"`
	Stat     Stat `json:"stat"`
}

type Stat struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonType struct {
	Slot int  `json:"slot"`
	Type Type `json:"type"`
}

type Type struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func getData(url string) ([]byte, error) {

	res, err := http.Get(url)
	if err != nil {
		return []byte{}, err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		err := fmt.Errorf("response failed with status code %d: %s", res.StatusCode, http.StatusText(res.StatusCode))
		return []byte{}, err
	}
	if err != nil {
		return []byte{}, err
	}

	return body, nil
}

func formattedAreas(d []byte) (LocationAreaResponse, error) {
	areas := LocationAreaResponse{}

	err := json.Unmarshal(d, &areas)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	return areas, nil
}

func formattedEncounters(d []byte) (Encounters, error) {
	encounters := Encounters{}

	err := json.Unmarshal(d, &encounters)
	if err != nil {
		return Encounters{}, err
	}
	return encounters, nil
}

func formattedPokemonDetails(d []byte) (PokemonDetails, error) {
	details := PokemonDetails{}

	err := json.Unmarshal(d, &details)
	if err != nil {
		return PokemonDetails{}, err
	}
	return details, nil
}
