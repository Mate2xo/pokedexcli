// Package pokeapi gets and decodes data from the PokeApi.
// Each endpoint is represented through an exported function.
package pokeapi

import (
	"encoding/json"
	"fmt"
)

type LocationAreasResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type LocationAreaResponse struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (client *Client) LocationAreas(pageURL *string) (LocationAreasResponse, error) {
	url := baseURL + "location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	body, err := client.fetchOrGetBody(url)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	locationAreasResponse := LocationAreasResponse{}
	err = json.Unmarshal(body, &locationAreasResponse)
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("while decoding `response.Body` -> %v", err)
	}
	return locationAreasResponse, nil
}

func (client Client) LocationArea(name string) (LocationAreaResponse, error) {
	url := baseURL + "location-area/" + name

	body, err := client.fetchOrGetBody(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	if string(body) == "Not Found" {
		return LocationAreaResponse{}, fmt.Errorf("location area '%s' not found", name)
	}

	locationAreaResponse := LocationAreaResponse{}
	err = json.Unmarshal(body, &locationAreaResponse)
	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("while decoding `response.Body` -> %v", err)
	}

	return locationAreaResponse, nil
}
