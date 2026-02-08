// Package pokeapi provides functions to get data from the PokeAPI
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/esardaya/pokedexcli/internal/pokecache"
)

type PaginationResult[TResult any] struct {
	Next     *string   `json:"next"`
	Previous *string   `json:"previous"`
	Results  []TResult `json:"results"`
}

type LocationArea struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type LocationAreaDetails struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		}
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		}
	} `json:"types"`
}

const (
	baseURL              = "https://pokeapi.co/api/v2"
	cacheCleanupInterval = 30 * time.Second
)

var cache pokecache.Cache = pokecache.NewCache(cacheCleanupInterval)

func GetLocationAreas(URL *string) (PaginationResult[LocationArea], error) {
	requestURL := fmt.Sprintf("%s/location-area?limit=20", baseURL)
	if URL != nil {
		requestURL = *URL
	}

	return issueRequest[PaginationResult[LocationArea]](requestURL)
}

func GetLocationAreaDetails(name string) (LocationAreaDetails, error) {
	requestURL := fmt.Sprintf("%s/location-area/%s", baseURL, name)
	return issueRequest[LocationAreaDetails](requestURL)
}

func GetPokemon(name string) (Pokemon, error) {
	requestURL := fmt.Sprintf("%s/pokemon/%s", baseURL, name)
	return issueRequest[Pokemon](requestURL)
}

func issueRequest[TResponse any](URL string) (TResponse, error) {
	var response TResponse
	if data, ok := cache.Get(URL); ok {
		err := json.Unmarshal(data, &response)
		if err == nil {
			// No errors, so just return the cached value.
			// In case of error, call the API again.
			return response, err
		}
	}

	res, err := http.Get(URL)
	if err != nil {
		return response, err
	}

	defer func() {
		_ = res.Body.Close()
	}()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return response, err
	}

	cache.Add(URL, data)

	err = json.Unmarshal(data, &response)
	return response, err
}
