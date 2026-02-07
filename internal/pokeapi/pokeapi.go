// Package pokeapi provides functions to get data from the PokeAPI
package pokeapi

import (
	"encoding/json"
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

var cache pokecache.Cache = pokecache.NewCache(2 * time.Second)

const baseURL = "https://pokeapi.co/api/v2/"

func GetLocationAreas(URL *string) (PaginationResult[LocationArea], error) {
	requestURL := baseURL + "location-area?limit=20"
	if URL != nil {
		requestURL = *URL
	}

	return issueRequest[PaginationResult[LocationArea]](requestURL)
}

func issueRequest[TResponse any](URL string) (TResponse, error) {
	var response TResponse
	if data, ok := cache.Get(URL); ok {
		err := json.Unmarshal(data, &response)
		if err != nil {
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
