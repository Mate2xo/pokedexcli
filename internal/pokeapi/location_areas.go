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

func (client *Client) fetchOrGetBody(url string) ([]byte, error) {
	cached, found := client.cache.Get(url)
	if found {
		return cached, nil
	} else {
		return client.getBody(url)
	}
}
