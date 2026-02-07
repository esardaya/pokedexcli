// Package pokeapi provides functions to get data from the PokeAPI
package pokeapi

import (
	"encoding/json"
	"net/http"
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
	res, err := http.Get(URL)
	if err != nil {
		return response, err
	}

	defer func() {
		_ = res.Body.Close()
	}()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&response)
	return response, err
}
