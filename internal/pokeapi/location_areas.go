// Package pokeapi gets and decodes data from the PokeApi.
// Each endpoint is represented through an exported function.
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (client Client) LocationAreas(pageURL *string) (LocationAreasResponse, error) {
	url := baseURL + "location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	response, err := client.http.Get(url)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return LocationAreasResponse{}, err
	}
	defer response.Body.Close()

	locationAreasResponse := LocationAreasResponse{}
	err = json.Unmarshal(body, &locationAreasResponse)
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("while decoding `response.Body` -> %v", err)
	}
	return locationAreasResponse, nil
}

type LocationAreasResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}
